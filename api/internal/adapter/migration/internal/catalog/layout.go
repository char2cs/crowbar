package catalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func PlanLedgerLayout(
	context.Context,
	migrate.Env,
) (
	migrate.Plan,
	error,
) {
	return migrate.Plan{Actions: []migrate.Action{{Kind: migrate.Record, Subject: "LAYOUT 0 -> 1", Count: 1}}}, nil
}

func RecordLayout(
	context.Context,
	migrate.Env,
	*migrate.Checkpoints,
) (
	migrate.Counts,
	error,
) {
	return nil, nil
}
