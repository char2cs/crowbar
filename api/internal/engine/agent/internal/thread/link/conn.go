package link

import (
	"context"
	"sync/atomic"

	modeltemplate "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type Conn[D Driver, A any] struct {
	Driver   D
	Agent    A
	Template modeltemplate.Values

	cancel   context.CancelFunc
	kill     func()
	gone     chan struct{}
	detached atomic.Bool
	lost     atomic.Pointer[string]
}

func NewConn[D Driver, A any](
	driver D,
	cancel context.CancelFunc,
	kill func(),
) *Conn[D, A] {
	return &Conn[D, A]{Driver: driver, cancel: cancel, kill: kill, gone: make(chan struct{})}
}

func (c *Conn[D, A]) Bind(
	agent A,
	template modeltemplate.Values,
) {
	c.Agent, c.Template = agent, template
}

func (c *Conn[D, A]) Gone() <-chan struct{} {
	return c.gone
}

func (c *Conn[D, A]) Detach() {
	c.detached.Store(true)
}

func (c *Conn[D, A]) Detached() bool {
	return c.detached.Load()
}

func (c *Conn[D, A]) Lose(
	reason string,
) {
	c.lost.Store(&reason)
}

func (c *Conn[D, A]) LostReason() string {
	if reason := c.lost.Load(); reason != nil {
		return *reason
	}
	return ""
}
