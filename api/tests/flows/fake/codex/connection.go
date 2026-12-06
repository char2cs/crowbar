package codex

import (
	"context"
	"fmt"
	"io"
	"sync"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

type connection struct {
	app         *app
	wire        *wire
	turns       *turns
	running     sync.WaitGroup
	fatal       chan error
	exitDelayMS atomic.Int64
}

func newConnection(
	app *app,
	out io.Writer,
) *connection {
	return &connection{app: app, wire: newWire(out), turns: newTurns(), fatal: make(chan error, 1)}
}

func (c *connection) serve(
	ctx context.Context,
	in io.Reader,
) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer c.shutdown(cancel)
	lines := readLines(ctx, in)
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
	t *turn,
	steps []script.Step,
) {
	ctx, cancel := context.WithCancelCause(ctx)
	c.turns.add(t.id, cancel)
	c.spawn(func() error {
		defer c.turns.remove(t.id)
		defer cancel(nil)
		return runTurn(ctx, t, steps)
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
	cancel(errShutdown)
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
	received, ok := decodeFrame(line)
	if !ok {
		return nil
	}
	if received.isResponse() {
		c.wire.answer(received)
		return nil
	}
	if received.isRequest() {
		return c.handle(ctx, received)
	}
	return nil
}

func (c *connection) handle(
	ctx context.Context,
	request frame,
) error {
	handle, known := requestHandlers()[request.Method]
	if !known {
		return c.wire.reply(request.ID, map[string]any{})
	}
	return handle(ctx, c, request)
}
