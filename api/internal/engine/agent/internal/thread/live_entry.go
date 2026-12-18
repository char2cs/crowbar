package thread

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type liveEntry[X any] struct {
	runner      session.Runner
	turnOrder   *sync.Mutex
	started     bool
	exitedEarly bool
	exiting     bool
	claimed     bool
	exited      chan struct{}
	cause       string
	exit        X
}
