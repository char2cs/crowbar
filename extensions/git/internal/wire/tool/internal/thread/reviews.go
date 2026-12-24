package thread

import (
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
)

type Reviews interface {
	List(
		owner string,
		withResolved bool,
	) (
		threads []discussion.Thread,
		err error,
	)
}
