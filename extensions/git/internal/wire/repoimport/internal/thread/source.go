package thread

import (
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

type Source interface {
	Create(spec state.Spec) (
		id string,
		err error,
	)
	List(folder string) (
		listed []state.Thread,
		err error,
	)
}
