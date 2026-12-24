package thread

import (
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
)

type Reviews interface {
	Placed(owner string) (
		threads []discussion.Thread,
		err error,
	)
}
