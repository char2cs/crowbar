package link

import (
	"context"
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type Conn[D io.Closer, A any] struct {
	Driver   D
	Agent    A
	Template template.Values
	Departure
	Loss
	Retirement
}

func NewConn[D io.Closer, A any](
	driver D,
	cancel context.CancelFunc,
	kill func(),
) *Conn[D, A] {
	state := &connecting{closer: driver, cancel: cancel, kill: kill, gone: make(chan struct{})}
	return &Conn[D, A]{Driver: driver, Departure: state, Loss: state, Retirement: state}
}
