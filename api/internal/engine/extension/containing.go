package extension

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const inflightFailure = "extension: in-flight marker of %s: %w"

func (e *Extension) standard(
	ctx context.Context,
	id domain.ExtensionID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return e.marked(ctx, id, e.containment.Run, invoke)
}

func (e *Extension) pulled(
	ctx context.Context,
	id domain.ExtensionID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return e.marked(ctx, id, e.containment.RunPulled, invoke)
}

func (e *Extension) marked(
	ctx context.Context,
	id domain.ExtensionID,
	run runner,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	if err = e.inflight.Enter(id); err != nil {
		return nil, fmt.Errorf(inflightFailure, id, err)
	}
	results, err = run(ctx, id, invoke)
	leaveErr := e.inflight.Leave(id)
	if leaveErr != nil {
		leaveErr = fmt.Errorf(inflightFailure, id, leaveErr)
	}
	return results, errors.Join(err, leaveErr)
}
