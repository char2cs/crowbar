package carrier

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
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
	held *lease.Hold,
	sending submission.Request[*mapping.AliasDescriptor],
	planned modeldelivery.Plan[*mapping.AliasDescriptor],
) (
	modeldelivery.Plan[*mapping.AliasDescriptor],
	error,
) {
	if planned.Outgoing.ID == "" {
		return planned, nil
	}
	if err := d.displaceOutgoing(ctx, held, sending.Record.ID, sending.ID, planned.Outgoing.ID); err != nil {
		return planned, err
	}
	replanned, err := d.deps.Resolve(ctx, sending.Record.ID, planned.Provider, planned.Outgoing, planned.Descriptor)
	replanned.Selection = planned.Selection
	return replanned, err
}

func (d *Displacer) displaceOutgoing(
	ctx context.Context,
	held *lease.Hold,
	threadID string,
	requestID string,
	liveRunnerID string,
) error {
	if err := d.endIdle(ctx, threadID, liveRunnerID); err != nil {
		return err
	}
	quit := func() error { return d.deps.QuitOutgoing(ctx, threadID) }
	if err := held.Outside(ctx, quit); err != nil {
		return err
	}
	st, err := d.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: send: %w", err)
	}
	receipt, _ := st.Receipt(requestID)
	_, taken := d.deps.ByThread(threadID)
	if taken || receipt.Status != prompt.PromptStatusPending {
		return submission.ErrBusy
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
	d.deps.InTurnOrder(threadID, func() {
		if err = d.deps.RequireIdle(ctx, threadID, liveRunnerID); err == nil {
			d.deps.MarkDisplaced(threadID)
		}
	})
	return err
}
