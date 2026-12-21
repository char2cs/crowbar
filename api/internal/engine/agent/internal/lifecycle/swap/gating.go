package swap

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type gating struct {
	settled     SwitchSettled
	settleStale func(ctx context.Context, threadID string) error
	store       port.Ledger
	waitOut     func(ctx context.Context, hold lease.Hold, threadID string) (waited bool, err error)
}

func NewSwitchGate(
	settled SwitchSettled,
	settleStale func(ctx context.Context, threadID string) error,
	store port.Ledger,
	waitOut func(ctx context.Context, hold lease.Hold, threadID string) (waited bool, err error),
) SwitchGate {
	return &gating{settled: settled, settleStale: settleStale, store: store, waitOut: waitOut}
}

func (g *gating) Clear(
	ctx context.Context,
	hold lease.Hold,
	threadID string,
) (
	retry bool,
	err error,
) {
	if err = g.settled.Wait(ctx, hold, threadID); err != nil {
		return false, err
	}
	if err = g.settleStale(ctx, threadID); err != nil {
		return false, err
	}
	st, err := g.store.State(ctx, threadID)
	if err != nil {
		return false, fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	if st.Busy() {
		return false, record.ErrBusy
	}
	return g.waitOut(ctx, hold, threadID)
}
