package thread

import (
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
)

type Comments interface {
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
}
