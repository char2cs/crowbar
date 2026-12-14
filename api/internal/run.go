package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

func (c *Container) serve(
	run func() error,
) {
	c.serving.Go(func() { c.serveErr <- run() })
}

func (c *Container) Run(
	ctx context.Context,
) error {
	if c.stack != nil {
		c.serve(c.stack.layers.hooks.Serve)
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
