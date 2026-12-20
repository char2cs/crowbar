package thread

import (
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

type Source interface {
	Get(id string) (
		found state.Thread,
		err error,
	)
	Move(
		id string,
		folder string,
		prepare *string,
		prepareValues *string,
	) error
}
