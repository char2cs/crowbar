package finish

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Report(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	id string,
	progress domainoperation.Progress,
) error {
	_, err := tx.Mutate(ctx, ops, clock, id, lapse.UnlessLapsed(reporting(progress)))
	return err
}

func reporting(
	progress domainoperation.Progress,
) tx.Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		if !op.State.Open() {
			return op, fmt.Errorf("operation %s: cannot progress while %s: %w", op.ID, op.State, problem.ErrConflict)
		}
		op.Progress = progress
		op.Lease = op.Lease.Renew(now)
		return tx.Touched(op, now), nil
	}
}
