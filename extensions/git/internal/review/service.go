package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/viewed"
)

type Service interface {
	Actions() map[string]route.ActionFunc
	List(owner string) (
		threads []discussion.Thread,
		err error,
	)
	Post(
		owner string,
		in discussion.PostInput,
	) (
		thread discussion.Thread,
		err error,
	)
	Reply(
		owner string,
		id string,
		in discussion.Comment,
	) (
		thread discussion.Thread,
		err error,
	)
	Resolve(
		owner string,
		id string,
	) (
		thread discussion.Thread,
		err error,
	)
	Unresolve(
		owner string,
		id string,
	) (
		thread discussion.Thread,
		err error,
	)
	EditMessage(
		owner string,
		id string,
		messageID string,
		body string,
	) (
		thread discussion.Thread,
		err error,
	)
	DeleteMessage(
		owner string,
		id string,
		messageID string,
	) (
		thread discussion.Thread,
		err error,
	)
	DeleteThread(
		owner string,
		id string,
	) error
	Viewed(
		owner string,
		from string,
	) (
		page viewed.Page,
		err error,
	)
	MarkViewed(
		owner string,
		marks []change.ViewedMark,
	) error
	ClearViewed(
		owner string,
		paths []string,
	) error
}
