package carry

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/request"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Displacer struct {
	deps DisplacerDeps
}

func NewDisplacer(
	deps DisplacerDeps,
) *Displacer {
	return &Displacer{deps: deps}
}

func (d *Displacer) Displace(
	ctx context.Context,
	held *hold.Hold,
	sending request.Request,
	planned delivery.Plan,
) (
	delivery.Plan,
	error,
) {
	if planned.Outgoing.ID == "" {
		return planned, nil
	}
	if err := d.displaceOutgoing(ctx, held, sending.Record.ID, sending.ID, planned.Outgoing.ID); err != nil {
		return planned, err
	}
	replanned, err := d.deps.Resolver.Resolve(ctx, sending.Record.ID, planned.Provider, planned.Outgoing, planned.Descriptor)
	replanned.Selection = planned.Selection
	return replanned, err
}

func (d *Displacer) displaceOutgoing(
	ctx context.Context,
	held *hold.Hold,
	threadID string,
	requestID string,
	liveRunnerID string,
) error {
	if err := d.endIdle(ctx, threadID, liveRunnerID); err != nil {
		return err
	}
	quit := func() error { return d.deps.Quit.QuitOutgoing(ctx, threadID) }
	if err := held.Outside(ctx, quit); err != nil {
		return err
	}
	st, err := d.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: send: %w", err)
	}
	receipt, _ := st.Receipt(requestID)
	_, taken := d.deps.Runners.ByThread(threadID)
	if taken || receipt.Status != transcript.LedgerPromptStatusPending {
		return refusal.ErrBusy
	}
	return nil
}

func (d *Displacer) endIdle(
	ctx context.Context,
	threadID string,
	liveRunnerID string,
) (
	err error,
) {
	d.deps.Order.InTurnOrder(threadID, func() {
		if err = d.deps.Guard.RequireIdle(ctx, threadID, liveRunnerID); err == nil {
			d.deps.Quit.MarkDisplaced(threadID)
		}
	})
	return err
}
