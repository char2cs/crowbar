package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type Comments interface {
	Post(
		owner string,
		in review.PostInput,
	) (
		thread review.Thread,
		err error,
	)
	Reply(
		owner string,
		id string,
		in review.Comment,
	) (
		thread review.Thread,
		err error,
	)
	Resolve(
		owner string,
		id string,
	) (
		thread review.Thread,
		err error,
	)
}
