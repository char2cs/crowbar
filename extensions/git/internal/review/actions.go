package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/draft"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/input"
	"github.com/char2cs/crowbar/extensions/git/internal/review/placement"
)

const (
	ActionList          = "git.review-list"
	ActionPost          = "git.review-post"
	ActionReply         = "git.review-reply"
	ActionResolve       = "git.review-resolve"
	ActionDeleteThread  = "git.review-delete-thread"
	ActionDeleteMessage = "git.review-delete-message"
	ActionEditMessage   = "git.review-edit-message"
	ActionViewed        = "git.viewed"
)

func (s *reviewService) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		ActionList:          handle(s.list),
		ActionPost:          handle(s.post),
		ActionReply:         handle(s.reply),
		ActionResolve:       handle(s.resolve),
		ActionDeleteThread:  handle(s.deleteThread),
		ActionDeleteMessage: handle(s.deleteMessage),
		ActionEditMessage:   handle(s.editMessage),
		ActionViewed:        handle(s.touchViewed),
	}
}

func (s *reviewService) list(
	owner string,
	_ struct{},
) (
	reply any,
	err error,
) {
	threads, err := s.List(owner)
	if err != nil {
		return nil, err
	}
	return placement.Threads(s.files, threads), nil
}

func (s *reviewService) post(
	owner string,
	values input.PostValues,
) (
	reply any,
	err error,
) {
	return s.Post(owner, discussion.PostInput{
		Comment:    discussion.Comment{Author: values.Author, IsAgent: values.IsAgent, Body: values.Body},
		FilePath:   values.FilePath,
		LineNumber: values.LineNumber,
		StartLine:  values.StartLine,
		EndLine:    values.EndLine,
		Side:       values.Side,
	})
}

func (s *reviewService) reply(
	owner string,
	values input.ReplyValues,
) (
	reply any,
	err error,
) {
	return s.Reply(owner, values.Thread, discussion.Comment{
		Author:  values.Author,
		IsAgent: values.IsAgent,
		Body:    values.Body,
	})
}

func (s *reviewService) resolve(
	owner string,
	values input.ResolveValues,
) (
	reply any,
	err error,
) {
	if values.Resolved {
		return s.Resolve(owner, values.Thread)
	}
	return s.Unresolve(owner, values.Thread)
}

func (s *reviewService) deleteThread(
	owner string,
	values input.ThreadValues,
) (
	reply any,
	err error,
) {
	return nil, s.DeleteThread(owner, values.Thread)
}

func (s *reviewService) deleteMessage(
	owner string,
	values draft.MessageValues,
) (
	reply any,
	err error,
) {
	return s.DeleteMessage(owner, values.Thread, values.Message)
}

func (s *reviewService) editMessage(
	owner string,
	values draft.EditValues,
) (
	reply any,
	err error,
) {
	return s.EditMessage(owner, values.Thread, values.Message, values.Body)
}
