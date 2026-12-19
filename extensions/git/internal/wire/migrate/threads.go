package migrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type Threads interface {
	Get(id string) (
		found thread.Thread,
		err error,
	)
	Move(
		id string,
		folder string,
		prepare *string,
		prepareValues *string,
	) error
}
