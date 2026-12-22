package failure

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fail struct {
	threads    Threads
	operations Operations
}

func New(
	threads Threads,
	operations Operations,
) Failer {
	return &fail{threads: threads, operations: operations}
}

func (f *fail) Run(
	ctx context.Context,
	id string,
	cause error,
) error {
	if _, err := f.threads.Fail(ctx, id, problem.Of(cause).Message); err != nil {
		return fmt.Errorf("newthread: fail %s: thread: %w", id, err)
	}
	_, err := f.operations.Fail(ctx, id, cause)
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return fmt.Errorf("newthread: fail %s: operation: %w", id, err)
	}
	return nil
}
