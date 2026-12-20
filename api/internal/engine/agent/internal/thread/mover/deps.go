package mover

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Ledger    port.Ledger
	Placement port.Placement
	Records   Records
	SpaceRoot func(ctx context.Context, spaceID string) (string, error)
}
