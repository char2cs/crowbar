package stub

import (
	"context"

	threadrunning "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/running"
)

type Stopper struct {
	Running *threadrunning.Running
	Stopped []string
}

func (s *Stopper) Stop(
	_ context.Context,
	id string,
) error {
	s.Stopped = append(s.Stopped, id)
	s.Running.End(id)
	return nil
}
