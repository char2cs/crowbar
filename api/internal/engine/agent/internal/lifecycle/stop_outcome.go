package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type stopOutcome struct {
	runner  model.Runner
	retire  bool
	waitFor <-chan struct{}
}
