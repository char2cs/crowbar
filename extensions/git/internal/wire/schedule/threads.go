package schedule

import (
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type Threads interface {
	List(folder string) (
		listed []hostthread.Thread,
		err error,
	)
	Get(id string) (
		thread hostthread.Thread,
		err error,
	)
}
