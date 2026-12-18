package thread

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type LiveView struct {
	Runner  session.Runner
	Started bool
	Exiting bool
	Claimed bool
	Exited  <-chan struct{}
}
