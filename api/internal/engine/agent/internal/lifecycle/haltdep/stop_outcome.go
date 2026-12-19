package haltdep

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type StopOutcome struct {
	Runner  model.Runner
	Retire  bool
	WaitFor <-chan struct{}
}
