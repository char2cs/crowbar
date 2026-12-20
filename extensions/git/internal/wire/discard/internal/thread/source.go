package thread

import (
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type Source interface {
	List(folder string) (
		listed []hostthread.Thread,
		err error,
	)
	Delete(id string) error
}
