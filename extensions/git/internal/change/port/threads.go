package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type Threads interface {
	List(owner string) (
		threads []review.Thread,
		err error,
	)
}
