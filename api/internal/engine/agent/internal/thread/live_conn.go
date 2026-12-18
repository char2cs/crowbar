package thread

import (
	"context"
	"sync/atomic"

	modeltemplate "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type LiveConn[D LiveDriver, A any] struct {
	Driver   D
	Agent    A
	Template modeltemplate.Ctx

	cancel   context.CancelFunc
	kill     func()
	gone     chan struct{}
	detached atomic.Bool
	lost     atomic.Pointer[string]
}

func NewLiveConn[D LiveDriver, A any](
	driver D,
	cancel context.CancelFunc,
	kill func(),
) *LiveConn[D, A] {
	return &LiveConn[D, A]{Driver: driver, cancel: cancel, kill: kill, gone: make(chan struct{})}
}

func (c *LiveConn[D, A]) Bind(
	agent A,
	template modeltemplate.Ctx,
) {
	c.Agent, c.Template = agent, template
}

func (c *LiveConn[D, A]) Gone() <-chan struct{} {
	return c.gone
}

func (c *LiveConn[D, A]) Detach() {
	c.detached.Store(true)
}

func (c *LiveConn[D, A]) Detached() bool {
	return c.detached.Load()
}

func (c *LiveConn[D, A]) Lose(
	reason string,
) {
	c.lost.Store(&reason)
}

func (c *LiveConn[D, A]) LostReason() string {
	if reason := c.lost.Load(); reason != nil {
		return *reason
	}
	return ""
}
