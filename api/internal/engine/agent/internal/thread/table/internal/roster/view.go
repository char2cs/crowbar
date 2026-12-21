package roster

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type View struct {
	Runner  model.Runner
	Started bool
	Exiting bool
	Claimed bool
	Exited  <-chan struct{}
}
