package harness

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

const (
	readyDeadline = 30 * time.Second
	readyPoll     = 50 * time.Millisecond
)

var ErrNotReady = errors.New("soak: the engine never reached the state the flow needs")

func Until(
	ctx context.Context,
	flow Flow,
	action string,
	args map[string]any,
	ready func(client.Response) bool,
) error {
	ctx, cancel := context.WithTimeout(ctx, readyDeadline)
	defer cancel()
	ticks, stop := flow.Clock.Ticker(readyPoll)
	defer stop()
	var last error
	for {
		response, err := flow.Caller.Call(ctx, action, args)
		if err == nil && ready(response) {
			return nil
		}
		last = err
		select {
		case <-ticks:
		case <-ctx.Done():
			return fmt.Errorf("wait for %s: %w", action, errors.Join(ErrNotReady, ctx.Err(), last))
		}
	}
}
