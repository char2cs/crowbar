package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/state"
)

type Reader interface {
	List(folder string) (listed []state.Thread, err error)
	Get(id string) (thread state.Thread, err error)
	Running(folder string) (running bool, err error)
}
