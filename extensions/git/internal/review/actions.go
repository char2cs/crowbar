package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/draft"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/input"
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

func (s *reviewService) list(values input.Target) (
	reply any,
	err error,
) {
	return s.List(values.Workspace)
}

func (s *reviewService) post(values input.PostValues) (
	reply any,
	err error,
) {
	return s.Post(values.Workspace, discussion.PostInput{
		Comment:    discussion.Comment{Author: values.Author, IsAgent: values.IsAgent, Body: values.Body},
		FilePath:   values.FilePath,
		LineNumber: values.LineNumber,
		StartLine:  values.StartLine,
		EndLine:    values.EndLine,
		Side:       values.Side,
	})
}

func (s *reviewService) reply(values input.ReplyValues) (
	reply any,
	err error,
) {
	return s.Reply(values.Workspace, values.Thread, discussion.Comment{
		Author:  values.Author,
		IsAgent: values.IsAgent,
		Body:    values.Body,
	})
}

func (s *reviewService) resolve(values input.ResolveValues) (
	reply any,
	err error,
) {
	if values.Resolved {
		return s.Resolve(values.Workspace, values.Thread)
	}
	return s.Unresolve(values.Workspace, values.Thread)
}

func (s *reviewService) deleteThread(values input.ThreadValues) (
	reply any,
	err error,
) {
	return nil, s.DeleteThread(values.Workspace, values.Thread)
}

func (s *reviewService) deleteMessage(values draft.MessageValues) (
	reply any,
	err error,
) {
	return s.DeleteMessage(values.Workspace, values.Thread, values.Message)
}

func (s *reviewService) editMessage(values draft.EditValues) (
	reply any,
	err error,
) {
	return s.EditMessage(values.Workspace, values.Thread, values.Message, values.Body)
}
