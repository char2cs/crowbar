package link

import (
	"context"
	"io"
	"sync/atomic"
)

type connecting struct {
	closer   io.Closer
	cancel   context.CancelFunc
	kill     func()
	gone     chan struct{}
	detached atomic.Bool
	lost     atomic.Pointer[string]
}

func (c *connecting) Gone() <-chan struct{} {
	return c.gone
}

func (c *connecting) Detach() {
	c.detached.Store(true)
}

func (c *connecting) Detached() bool {
	return c.detached.Load()
}

func (c *connecting) Lose(
	reason string,
) {
	c.lost.Store(&reason)
}

func (c *connecting) LostReason() string {
	if reason := c.lost.Load(); reason != nil {
		return *reason
	}
	return ""
}

func (c *connecting) Retire() error {
	c.cancel()
	err := c.closer.Close()
	c.kill()
	close(c.gone)
	return err
}
