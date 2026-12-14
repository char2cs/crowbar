package extkit

import (
	"context"
	"time"
)

type lanesCall struct {
	done     chan struct{}
	started  time.Time
	finished time.Time
	err      error
}

func (s *HarnessSession) startCall(
	ctx context.Context,
	extension string,
	action HarnessAction,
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
