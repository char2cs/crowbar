package discard

import (
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type Threads interface {
	List(folder string) (
		listed []hostthread.Thread,
		err error,
	)
	Delete(id string) error
}
