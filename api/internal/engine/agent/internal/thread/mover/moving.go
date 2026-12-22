package mover

import (
	"context"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	placementport "github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type moving struct {
	ledger    ledgerport.Ledger
	placement placementport.Placer
	records   Records
	spaceRoot func(ctx context.Context, spaceID string) (string, error)
}

func New(
	ledger ledgerport.Ledger,
	placement placementport.Placer,
	records Records,
	spaceRoot func(ctx context.Context, spaceID string) (string, error),
) Mover {
	return &moving{ledger: ledger, placement: placement, records: records, spaceRoot: spaceRoot}
}
