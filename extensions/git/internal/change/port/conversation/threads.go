package conversation

import (
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
)

type Threads interface {
	List(owner string) (
		threads []discussion.Thread,
		err error,
	)
}
