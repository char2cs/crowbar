package thread

import (
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

type Source interface {
	List(folder string) (
		listed []state.Thread,
		err error,
	)
	Delete(id string) error
}
