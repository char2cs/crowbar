package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/thread"
)

type ThreadReader interface {
	List(
		owner string,
		withResolved bool,
	) (
		threads []thread.Thread,
		err error,
	)
}
