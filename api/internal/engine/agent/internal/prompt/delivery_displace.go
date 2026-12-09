package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (p *Prompt) displaceForDelivery(
	ctx context.Context,
	held *thread.LiveHold,
	sending request,
	planned delivery,
) (
	delivery,
	error,
) {
	if planned.outgoing.ID == "" {
		return planned, nil
	}
	if err := p.displaceOutgoing(ctx, held, sending.record.ID, sending.id, planned.outgoing.ID); err != nil {
		return planned, err
	}
	replanned, err := p.resolveDelivery(ctx, sending.record.ID, planned.provider, planned.outgoing, planned.descriptor)
	replanned.selection = planned.selection
	return replanned, err
}

func (p *Prompt) displaceOutgoing(
	ctx context.Context,
	held *thread.LiveHold,
	threadID string,
	requestID string,
	liveRunnerID string,
) error {
	if err := p.endIdle(ctx, threadID, liveRunnerID); err != nil {
		return err
	}
	quit := func() error { return p.deps.Displacer.QuitOutgoing(ctx, threadID) }
	if err := held.Outside(ctx, quit); err != nil {
		return err
	}
	st, err := p.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: send: %w", err)
	}
	receipt, _ := st.Receipt(requestID)
	_, taken := p.deps.Runners.ByThread(threadID)
	if taken || receipt.Status != transcript.LedgerPromptStatusPending {
		return ErrBusy
	}
	return nil
}

func (p *Prompt) endIdle(
	ctx context.Context,
	threadID string,
	liveRunnerID string,
) (
	err error,
) {
	p.deps.Order.InTurnOrder(threadID, func() {
		if err = p.requireIdle(ctx, threadID, liveRunnerID); err == nil {
			p.deps.Displacer.MarkDisplaced(threadID)
		}
	})
	return err
}
