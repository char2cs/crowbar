package mover

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type moving struct {
	ledger    port.Ledger
	placement port.Placement
	records   Records
	spaceRoot func(ctx context.Context, spaceID string) (string, error)
}

func New(
	ledger port.Ledger,
	placement port.Placement,
	records Records,
	spaceRoot func(ctx context.Context, spaceID string) (string, error),
) Mover {
	return &moving{ledger: ledger, placement: placement, records: records, spaceRoot: spaceRoot}
}
