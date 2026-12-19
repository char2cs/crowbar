package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type Reviews interface {
	List(owner string) (
		threads []review.Thread,
		err error,
	)
}
