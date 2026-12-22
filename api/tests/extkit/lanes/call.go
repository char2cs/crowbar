package lanes

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

type lanesCall struct {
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
	call *lanesCall,
) {
	call = &lanesCall{done: make(chan struct{}), started: time.Now()}
	go func() {
		defer close(call.done)
		_, call.err = s.Act(ctx, extension, action)
		call.finished = time.Now()
	}()
	return call
}

func (c *lanesCall) latency() time.Duration {
	return c.finished.Sub(c.started)
}

func (c *lanesCall) over() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

func allOver(
	calls []*lanesCall,
) bool {
	for _, call := range calls {
		if !call.over() {
			return false
		}
	}
	return true
}
