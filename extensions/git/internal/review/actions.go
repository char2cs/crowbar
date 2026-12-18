package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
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
