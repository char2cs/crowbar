package watch

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

var ErrClosed = errors.New("watch: closed")

type owner[S any] struct {
	commands chan func(context.Context, S)
	stopping chan struct{}
	done     chan struct{}
	cancel   context.CancelFunc
}

func newOwner[S any](
	ctx context.Context,
	name string,
	state S,
	shutdown func(S),
) (
	o *owner[S],
) {
	o = &owner[S]{
		commands: make(chan func(context.Context, S)),
		stopping: make(chan struct{}),
		done:     make(chan struct{}),
	}
	loopCtx, cancel := context.WithCancel(ctx)
	o.cancel = cancel
	go o.loop(loopCtx, cancel, name, state, shutdown)
	return o
}

func (o *owner[S]) loop(
	ctx context.Context,
	cancel context.CancelFunc,
	name string,
	state S,
	shutdown func(S),
) {
	defer close(o.done)
	defer cancel()
	defer safego.Recover(name)
	defer shutdown(state)
	defer close(o.stopping)
	for {
		select {
		case cmd := <-o.commands:
			cmd(ctx, state)
		case <-ctx.Done():
			return
		}
	}
}

func (o *owner[S]) submit(
	cmd func(context.Context, S),
) error {
	finished := make(chan struct{})
	run := func(
		ctx context.Context,
		state S,
	) {
		defer close(finished)
		cmd(ctx, state)
	}
	select {
	case o.commands <- run:
	case <-o.stopping:
		return ErrClosed
	}
	select {
	case <-finished:
		return nil
	case <-o.done:
		return ErrClosed
	}
}

func (o *owner[S]) close() {
	o.cancel()
	<-o.done
}
