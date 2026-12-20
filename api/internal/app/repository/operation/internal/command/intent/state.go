package intent

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func SaveState(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	id string,
	state json.RawMessage,
) error {
	if !json.Valid(state) {
		return problem.New(problem.InvalidArgument, "retry state is not JSON")
	}
	_, err := tx.Mutate(ctx, ops, clock, id, saving(state))
	return err
}

func saving(
	state json.RawMessage,
) tx.Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		if !op.State.Open() {
			return op, fmt.Errorf("operation %s: cannot save state while %s: %w", op.ID, op.State, problem.ErrConflict)
		}
		op.RetryState = append(json.RawMessage(nil), state...)
		return tx.Touched(op, now), nil
	}
}

func ReadState(
	ctx context.Context,
	ops store.Operations,
	id string,
) (
	state json.RawMessage,
	err error,
) {
	found, err := ops.ByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, problem.New(problem.NotFound, "no operation "+id)
	}
	return found.RetryState, nil
}
