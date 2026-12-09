package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (p *Prompt) Retract(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	RetractResult,
	error,
) {
	var plan retraction
	hold, _, err := p.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return RetractResult{}, fmt.Errorf("prompt: retract: %w", err)
	}
	view, live := p.deps.Settling.View(threadID)
	_, _, err = p.deps.Ledger.Do(ctx, threadID, p.planInLedger(&plan, requestID, view.Runner.ID, live))
	carrierLive := live && plan.carrier != "" && view.Runner.ID == plan.carrier
	retiring := err == nil && carrierLive && p.signal(ctx, view.Runner, plan)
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

func (p *Prompt) planInLedger(
	plan *retraction,
	requestID string,
	runnerID string,
	live bool,
) func(
	st transcript.AliasLedgerState,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	return func(
		st transcript.AliasLedgerState,
	) (
		rows []transcript.AliasLedgerRow,
		err error,
	) {
		held := func(prompt transcript.AliasLedgerPrompt) bool { return live && p.cliHolds(runnerID, prompt) }
		*plan, err = planRetraction(st, requestID, held)
		return plan.rows, err
	}
}
