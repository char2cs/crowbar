package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

type Threads interface {
	List(folder string) (
		listed []state.Thread,
		err error,
	)
	Delete(id string) error
}
