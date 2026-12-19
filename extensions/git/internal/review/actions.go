package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/action"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/draft"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/value"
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

func (s *Service) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		ActionList:          action.Handle(s.list),
		ActionPost:          action.Handle(s.post),
		ActionReply:         action.Handle(s.reply),
		ActionResolve:       action.Handle(s.resolve),
		ActionDeleteThread:  action.Handle(s.deleteThread),
		ActionDeleteMessage: action.Handle(s.deleteMessage),
		ActionEditMessage:   action.Handle(s.editMessage),
		ActionViewed:        action.Handle(s.touchViewed),
	}
}

func (s *Service) list(values value.Target) (
	reply any,
	err error,
) {
	return s.List(values.Workspace)
}

func (s *Service) post(values value.PostValues) (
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

func (s *Service) reply(values value.ReplyValues) (
	reply any,
	err error,
) {
	return s.Reply(values.Workspace, values.Thread, discussion.Comment{
		Author:  values.Author,
		IsAgent: values.IsAgent,
		Body:    values.Body,
	})
}

func (s *Service) resolve(values value.ResolveValues) (
	reply any,
	err error,
) {
	if values.Resolved {
		return s.Resolve(values.Workspace, values.Thread)
	}
	return s.Unresolve(values.Workspace, values.Thread)
}

func (s *Service) deleteThread(values value.ThreadValues) (
	reply any,
	err error,
) {
	return nil, s.DeleteThread(values.Workspace, values.Thread)
}

func (s *Service) deleteMessage(values draft.MessageValues) (
	reply any,
	err error,
) {
	return s.DeleteMessage(values.Workspace, values.Thread, values.Message)
}

func (s *Service) editMessage(values draft.EditValues) (
	reply any,
	err error,
) {
	return s.EditMessage(values.Workspace, values.Thread, values.Message, values.Body)
}
