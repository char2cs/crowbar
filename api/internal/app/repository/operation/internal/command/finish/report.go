package finish

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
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
	return tx.WhileOpen("progress", func(op domainoperation.Operation) domainoperation.Operation {
		op.Progress = progress
		return op
	})
}
