package newthread

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Fail struct {
	threads    FailThreads
	operations FailOperations
}

func NewFail(
	threads FailThreads,
	operations FailOperations,
) *Fail {
	return &Fail{threads: threads, operations: operations}
}

func (f *Fail) Run(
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
