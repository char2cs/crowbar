package review

const (
	missingOwner    = "missing owner key"
	duplicateThread = "thread already exists"
)

type Service struct {
	records records
	events  Events
	calls   Calls
	avatars Avatars
	clock   Clock
	minter  Minter
}

func New(deps Deps) *Service {
	return &Service{
		records: records{reader: deps.Reader, writer: deps.Writer},
		events:  deps.Events,
		calls:   deps.Calls,
		avatars: deps.Avatars,
		clock:   deps.Clock,
		minter:  deps.Minter,
	}
}

func (s *Service) List(owner string) (
	threads []Thread,
	err error,
) {
	if err = requireOwner(owner); err != nil {
		return nil, err
	}
	threads, err = listThreads(s.records, owner)
	if err != nil {
		return nil, err
	}
	return s.withAvatars(threads), nil
}

func (s *Service) Post(
	owner string,
	in PostInput,
) (
	thread Thread,
	err error,
) {
	if err = requireOwner(owner); err != nil {
		return Thread{}, err
	}
	placed, err := anchorOf(in)
	if err != nil {
		return Thread{}, err
	}
	opened := s.opened(placed, in)
	thread, err = modify(s.records, threadKey(owner, opened.ID), func(
		current *Thread,
	) (
		Thread,
		error,
	) {
		if current != nil {
			return Thread{}, InvalidError{Reason: duplicateThread}
		}
		return opened, nil
	})
	return s.committed(owner, thread, err)
}

func (s *Service) Reply(
	owner string,
	id string,
	in Comment,
) (
	thread Thread,
	err error,
) {
	return s.amend(owner, id, appendMessage(s.message(in)))
}

func (s *Service) Resolve(
	owner string,
	id string,
) (
	thread Thread,
	err error,
) {
	return s.amend(owner, id, resolve())
}

func (s *Service) Unresolve(
	owner string,
	id string,
) (
	thread Thread,
	err error,
) {
	return s.amend(owner, id, reopen())
}

func (s *Service) EditMessage(
	owner string,
	id string,
	messageID string,
	body string,
) (
	thread Thread,
	err error,
) {
	return s.amend(owner, id, rewriteBody(messageID, body))
}

func (s *Service) DeleteMessage(
	owner string,
	id string,
	messageID string,
) (
	thread Thread,
	err error,
) {
	return s.amend(owner, id, dropMessage(messageID))
}

func (s *Service) DeleteThread(
	owner string,
	id string,
) error {
	if err := requireThread(owner, id); err != nil {
		return err
	}
	if err := remove(s.records, id, threadKey(owner, id)); err != nil {
		return err
	}
	if err := s.announceThreads(owner); err != nil {
		return AnnounceError{Err: err}
	}
	return nil
}

func (s *Service) amend(
	owner string,
	id string,
	apply threadChange,
) (
	thread Thread,
	err error,
) {
	if err = requireThread(owner, id); err != nil {
		return Thread{}, err
	}
	thread, err = modify(s.records, threadKey(owner, id), func(
		current *Thread,
	) (
		Thread,
		error,
	) {
		if current == nil {
			return Thread{}, NotFoundError{ID: id}
		}
		return apply(*current)
	})
	return s.committed(owner, thread, err)
}

func (s *Service) opened(
	placed anchor,
	in PostInput,
) Thread {
	return Thread{
		ID:         s.minter.Mint(),
		FilePath:   in.FilePath,
		LineNumber: in.LineNumber,
		StartLine:  placed.start,
		EndLine:    placed.end,
		Side:       in.Side,
		Status:     StatusOpen,
		Messages:   []Message{s.message(in.Comment)},
		CreatedAt:  s.clock.Now(),
	}
}

func (s *Service) message(in Comment) Message {
	return Message{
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
		return InvalidError{Reason: missingOwner}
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
	if !isThreadID(id) {
		return NotFoundError{ID: id}
	}
	return nil
}
