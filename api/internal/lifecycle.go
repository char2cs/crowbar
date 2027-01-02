package internal

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const (
	httpDrainGrace   = 1 * time.Second
	engineDrainGrace = 15 * time.Second
)

func (c *Container) release() error {
	c.exposure.Close()
	err := c.server.Close()
	c.serving.Wait()
	return errors.Join(err, c.closeSession())
}

func (c *Container) closeSession() error {
	if c.session == nil {
		return nil
	}
	return c.session.Close()
}

func (c *Container) shutdown(
	ctx context.Context,
) error {
	httpCtx, cancelHTTP := context.WithTimeout(context.WithoutCancel(ctx), httpDrainGrace)
	defer cancelHTTP()
	c.exposure.Close()
	c.silent.Close()
	err := c.server.Shutdown(httpCtx)
	if c.stack == nil {
		return err
	}
	err = errors.Join(err, c.hooks.Shutdown(httpCtx))
	return errors.Join(err, c.drainStack(context.WithoutCancel(ctx)))
}

func (c *Container) drainStack(
	ctx context.Context,
) error {
	drainCtx, cancelDrain := context.WithTimeout(ctx, engineDrainGrace)
	defer cancelDrain()
	return c.stack.Close(drainCtx)
}

func (c *Container) Close() {
	c.exposure.Close()
	errs := []error{c.server.Close()}
	if c.stack != nil {
		errs = append(errs, c.drainStack(context.Background()))
	}
	c.serving.Wait()
	errs = append(errs, c.closeSession())
	if err := errors.Join(errs...); err != nil {
		slog.Warn("internal: close", "err", err)
	}
}

func (c *Container) serve(
	run func() error,
) {
	c.serving.Go(func() { c.serveErr <- run() })
}

func (c *Container) Run(
	ctx context.Context,
) error {
	if c.stack != nil {
		c.serve(c.hooks.Serve)
	}
	select {
	case <-ctx.Done():
		err := c.shutdown(ctx)
		c.serving.Wait()
		return err
	case err := <-c.serveErr:
		return serveFailure(err)
	}
}

func serveFailure(
	err error,
) error {
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("internal: serve: %w", err)
}
