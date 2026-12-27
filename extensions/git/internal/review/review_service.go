package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/viewed"
	"github.com/char2cs/crowbar/extensions/git/internal/review/placement"
	"github.com/char2cs/crowbar/extensions/git/internal/review/port"
	"github.com/char2cs/crowbar/extensions/git/internal/review/record"
)

const (
	missingOwner    = "missing owner key"
	duplicateThread = "thread already exists"
)

type reviewService struct {
	records record.Store
	viewed  viewed.Marks
	events  port.Events
	calls   port.Calls
	avatars port.Avatars
	clock   port.Clock
	minter  port.Minter
	files   port.Files
}

func New(deps port.Deps) Service {
	records := record.Store{Reader: deps.Reader, Writer: deps.Writer}
	return &reviewService{
		records: records,
		viewed:  viewed.New(records),
		events:  deps.Events,
		calls:   deps.Calls,
		avatars: deps.Avatars,
		clock:   deps.Clock,
		minter:  deps.Minter,
		files:   deps.Files,
	}
}

func (s *reviewService) List(owner string) (
	threads []discussion.Thread,
	err error,
) {
	if err = requireOwner(owner); err != nil {
		return nil, err
	}
	threads, err = record.ListThreads(s.records, owner)
	if err != nil {
		return nil, err
	}
	return s.withAvatars(threads), nil
}

func (s *reviewService) Post(
	owner string,
	in discussion.PostInput,
) (
	thread discussion.Thread,
	err error,
) {
	if err = requireOwner(owner); err != nil {
		return discussion.Thread{}, err
	}
	placed, err := change.AnchorOf(in)
	if err != nil {
		return discussion.Thread{}, err
	}
	opened := placement.Anchored(s.files, s.opened(placed, in))
	thread, err = record.Modify(s.records, record.ThreadKey(owner, opened.ID), func(
		current *discussion.Thread,
	) (
		discussion.Thread,
		error,
	) {
		if current != nil {
			return discussion.Thread{}, fault.InvalidError{Reason: duplicateThread}
		}
		return opened, nil
	})
	return s.committed(owner, thread, err)
}

func (s *reviewService) Reply(
	owner string,
	id string,
	in discussion.Comment,
) (
	thread discussion.Thread,
	err error,
) {
	return s.amend(owner, id, change.AppendMessage(s.message(in)))
}

func (s *reviewService) Resolve(
	owner string,
	id string,
) (
	thread discussion.Thread,
	err error,
) {
	return s.amend(owner, id, change.Resolve())
}

func (s *reviewService) Unresolve(
	owner string,
	id string,
) (
	thread discussion.Thread,
	err error,
) {
	return s.amend(owner, id, change.Reopen())
}

func (s *reviewService) EditMessage(
	owner string,
	id string,
	messageID string,
	body string,
) (
	thread discussion.Thread,
	err error,
) {
	return s.amend(owner, id, change.RewriteBody(messageID, body))
}

func (s *reviewService) DeleteMessage(
	owner string,
	id string,
	messageID string,
) (
	thread discussion.Thread,
	err error,
) {
	return s.amend(owner, id, change.DropMessage(messageID))
}

func (s *reviewService) DeleteThread(
	owner string,
	id string,
) error {
	if err := requireThread(owner, id); err != nil {
		return err
	}
	if err := record.Remove(s.records, id, record.ThreadKey(owner, id)); err != nil {
		return err
	}
	if err := s.announceThreads(owner); err != nil {
		return fault.AnnounceError{Err: err}
	}
	return nil
}

func (s *reviewService) amend(
	owner string,
	id string,
	apply change.ThreadChange,
) (
	thread discussion.Thread,
	err error,
) {
	if err = requireThread(owner, id); err != nil {
		return discussion.Thread{}, err
	}
	thread, err = record.Modify(s.records, record.ThreadKey(owner, id), func(
		current *discussion.Thread,
	) (
		discussion.Thread,
		error,
	) {
		if current == nil {
			return discussion.Thread{}, fault.NotFoundError{ID: id}
		}
		return apply(*current)
	})
	return s.committed(owner, thread, err)
}

func (s *reviewService) opened(
	placed change.Anchor,
	in discussion.PostInput,
) discussion.Thread {
	return discussion.Thread{
		ID:         s.minter.Mint(),
		FilePath:   in.FilePath,
		LineNumber: in.LineNumber,
		StartLine:  placed.Start,
		EndLine:    placed.End,
		Side:       in.Side,
		Status:     discussion.StatusOpen,
		Messages:   []discussion.Message{s.message(in.Comment)},
		CreatedAt:  s.clock.Now(),
	}
}

func (s *reviewService) message(in discussion.Comment) discussion.Message {
	return discussion.Message{
		ID:         s.minter.Mint(),
		Author:     in.Author,
		IsAgent:    in.IsAgent,
		ProviderID: in.ProviderID,
		ChatID:     in.ChatID,
		Body:       in.Body,
		CreatedAt:  s.clock.Now(),
	}
}

func requireOwner(owner string) error {
	if owner == "" {
		return fault.InvalidError{Reason: missingOwner}
	}
	return nil
}

func requireThread(
	owner string,
	id string,
) error {
	if err := requireOwner(owner); err != nil {
		return err
	}
	if !record.IsThreadID(id) {
		return fault.NotFoundError{ID: id}
	}
	return nil
}
