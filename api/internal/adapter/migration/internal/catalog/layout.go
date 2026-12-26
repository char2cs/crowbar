package catalog

import (
	"context"

	migratechange "github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func PlanLedgerLayout(
	context.Context,
	migratestep.Env,
) (
	migratechange.Plan,
	error,
) {
	return migratechange.Plan{Actions: []migratechange.Action{{Kind: migratechange.Record, Subject: "LAYOUT 0 -> 1", Count: 1}}}, nil
}

func RecordLayout(
	context.Context,
	migratestep.Env,
	*savepoint.Checkpoints,
) (
	tally.Counts,
	error,
) {
	return nil, nil
}
