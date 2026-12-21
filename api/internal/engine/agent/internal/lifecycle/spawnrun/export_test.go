package spawnrun

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func BindLaunch(
	ctx context.Context,
	launch delivery.SessionLaunch,
	store port.Ledger,
	threadID string,
) error {
	return bindLaunch(ctx, launch, store, threadID)
}

func BindHandingRecord(
	ctx context.Context,
	launch delivery.SessionLaunch,
	store port.Ledger,
	threadID string,
) error {
	return bindHandingRecord(ctx, launch, store, threadID)
}
