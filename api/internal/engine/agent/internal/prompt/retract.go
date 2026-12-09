package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func (p *Prompt) Retract(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	RetractResult,
	error,
) {
	hold, _, err := p.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return RetractResult{}, fmt.Errorf("prompt: retract: %w", err)
	}
	view, live := p.deps.Settling.View(threadID)
	var plan retraction
	_, _, err = p.deps.Ledger.Do(ctx, threadID, func(st transcript.AliasLedgerState) ([]transcript.AliasLedgerRow, error) {
		held := func(prompt transcript.AliasLedgerPrompt) bool { return live && p.cliHolds(view.Runner.ID, prompt) }
		var planErr error
		plan, planErr = planRetraction(st, requestID, held)
		return plan.rows, planErr
	})
	retiring := err == nil && live && plan.carrier != "" && view.Runner.ID == plan.carrier &&
		p.signal(ctx, view.Runner, plan)
	hold.Release()
	if err != nil {
		return RetractResult{}, fmt.Errorf("prompt: retract: %w", err)
	}
	if !retiring {
		return plan.result, nil
	}
	if err := p.deps.Endings.EndMarked(ctx, view.Runner); err != nil {
		return RetractResult{}, fmt.Errorf("prompt: retract: %w", err)
	}
	return plan.result, nil
}

func (p *Prompt) signal(
	ctx context.Context,
	carrier model.Runner,
	plan retraction,
) bool {
	if plan.result.State == OutcomeInterrupted && p.deps.Interrupts.Interrupt(ctx, carrier) {
		return false
	}
	return p.deps.Endings.MarkEnding(carrier, plan.cause)
}

func (p *Prompt) cliHolds(
	runnerID string,
	prompt transcript.AliasLedgerPrompt,
) bool {
	if prompt.RunnerID != runnerID {
		return false
	}
	switch prompt.Delivery {
	case transcript.LedgerDeliveryAPI, transcript.LedgerDeliveryType:
		return true
	case transcript.LedgerDeliveryRestart:
		return p.deps.API.Connected(runnerID)
	}
	return false
}
