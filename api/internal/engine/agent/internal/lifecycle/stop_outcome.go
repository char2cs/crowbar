package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type stopOutcome struct {
	runner  session.Runner
	retire  bool
	waitFor <-chan struct{}
}
