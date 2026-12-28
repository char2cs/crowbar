package settle

import (
	"context"
	"fmt"
	"slices"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type openSettling struct {
	sweep ledgerport.Sweep
	stale Stale
}

func NewOpen(
	sweep ledgerport.Sweep,
	stale Stale,
) Stale {
	return &openSettling{sweep: sweep, stale: stale}
}

func (o *openSettling) Settle(
	ctx context.Context,
	threadID string,
) error {
	open, err := o.sweep.OpenChats(ctx)
	if err != nil {
		return fmt.Errorf("lifecycle: settle stale work: %w", err)
	}
	if !slices.Contains(open, threadID) {
		return nil
	}
	return o.stale.Settle(ctx, threadID)
}
