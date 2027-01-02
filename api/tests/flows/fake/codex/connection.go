package codex

import (
	"context"
	"fmt"
	"io"
	"sync"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/dispatch"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"
)

type connection struct {
	app         *app
	wire        *wire.Wire
	turns       *dispatch.Turns
	running     sync.WaitGroup
	fatal       chan error
	exitDelayMS atomic.Int64
	env         *turn.Env
}

func newConnection(
	app *app,
	out io.Writer,
) (
	c *connection,
) {
	c = &connection{app: app, wire: wire.NewWire(out), turns: dispatch.NewTurns(), fatal: make(chan error, 1)}
	c.env = &turn.Env{Wire: c.wire, Ids: app.ids, Pace: app.pace, Sessions: app.sessions, Tools: app.tools, ExitDelayMS: &c.exitDelayMS, Play: dispatch.PlaySteps}
	return c
}

func (c *connection) serve(
	ctx context.Context,
	in io.Reader,
) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer c.shutdown(cancel)
	lines := wire.ReadLines(ctx, in)
	for {
		if finished, err := c.step(ctx, lines); finished {
			return err
		}
	}
}

func (c *connection) step(
	ctx context.Context,
	lines <-chan []byte,
) (
	finished bool,
	err error,
) {
	select {
	case <-ctx.Done():
		return true, fmt.Errorf("serve: %w", context.Cause(ctx))
	case err = <-c.fatal:
		return true, err
	case line, open := <-lines:
		if !open {
			return true, c.closed(ctx)
		}
		err = c.route(ctx, line)
		return err != nil, err
	}
}

func (c *connection) launch(
	ctx context.Context,
	t *turn.Turn,
	steps []sequence.Step,
) {
	ctx, cancel := context.WithCancelCause(ctx)
	c.turns.Add(t.ID, cancel)
	c.spawn(func() error {
		defer c.turns.Remove(t.ID)
		defer cancel(nil)
		return dispatch.RunTurn(ctx, t, steps)
	})
}

func (c *connection) spawn(
	work func() error,
) {
	c.running.Add(1)
	go func() {
		defer c.running.Done()
		if err := work(); err != nil {
			c.report(err)
		}
	}()
}

func (c *connection) report(
	err error,
) {
	select {
	case c.fatal <- err:
	default:
	}
}

func (c *connection) shutdown(
	cancel context.CancelCauseFunc,
) {
	cancel(dispatch.ErrShutdown)
	c.running.Wait()
}

func (c *connection) closed(
	ctx context.Context,
) error {
	delay := int(c.exitDelayMS.Load())
	if delay <= 0 {
		return nil
	}
	return c.app.pace(ctx, delay)
}

func (c *connection) route(
	ctx context.Context,
	line []byte,
) error {
	received, ok := wire.DecodeFrame(line)
	if !ok {
		return nil
	}
	if received.IsResponse() {
		c.wire.Answer(received)
		return nil
	}
	if received.IsRequest() {
		return c.handle(ctx, received)
	}
	return nil
}

func (c *connection) handle(
	ctx context.Context,
	request wire.Frame,
) error {
	handle, known := requestHandlers()[request.Method]
	if !known {
		return c.wire.Reply(request.ID, map[string]any{})
	}
	return handle(ctx, c, request)
}
