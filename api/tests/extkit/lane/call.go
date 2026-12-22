package lane

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

type call struct {
	done     chan struct{}
	started  time.Time
	finished time.Time
	err      error
}

func startCall(
	ctx context.Context,
	s *session.Session,
	extension string,
	action session.Action,
) (
	running *call,
) {
	running = &call{done: make(chan struct{}), started: time.Now()}
	go func() {
		defer close(running.done)
		_, running.err = s.Act(ctx, extension, action)
		running.finished = time.Now()
	}()
	return running
}

func (c *call) latency() time.Duration {
	return c.finished.Sub(c.started)
}

func (c *call) over() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

func allOver(
	calls []*call,
) bool {
	for _, call := range calls {
		if !call.over() {
			return false
		}
	}
	return true
}
