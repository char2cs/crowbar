package sidebar

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

var errStreamEnded = errors.New("budget: the space stream ended")

type sidebar struct {
	open     session.Session
	where    session.Target
	trees    []worktree
	baseline int64
}

func watching(
	measure func(context.Context, sidebar) (limit.Verdict, error),
) func(context.Context, sidebar) (limit.Verdict, error) {
	return func(
		ctx context.Context,
		held sidebar,
	) (
		limit.Verdict,
		error,
	) {
		return watched(ctx, held, measure)
	}
}

func watched(
	ctx context.Context,
	held sidebar,
	measure func(context.Context, sidebar) (limit.Verdict, error),
) (
	verdict limit.Verdict,
	err error,
) {
	stream, err := held.open.Watch(ctx, held.where.Space)
	if err != nil {
		return verdict, err
	}
	drained := drain(ctx, stream)
	verdict, err = measure(ctx, held)
	lost := endedEarly(drained)
	closeErr := stream.Close()
	<-drained
	return verdict, errors.Join(err, lost, closeErr)
}

func endedEarly(
	drained <-chan error,
) error {
	select {
	case err := <-drained:
		return fmt.Errorf("%w: %w", errStreamEnded, err)
	default:
		return nil
	}
}

func drain(
	ctx context.Context,
	stream *client.Stream,
) (
	drained chan error,
) {
	drained = make(chan error, 1)
	go func() {
		defer close(drained)
		drained <- readAll(ctx, stream)
	}()
	return drained
}

func readAll(
	ctx context.Context,
	stream *client.Stream,
) error {
	for {
		if _, err := stream.Read(ctx, deadline(ctx)); err != nil {
			return err
		}
	}
}
