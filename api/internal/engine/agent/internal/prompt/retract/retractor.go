package retract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Retractor struct {
	deps Deps
}

func New(
	deps Deps,
) *Retractor {
	return &Retractor{deps: deps}
}

func (r *Retractor) Retract(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	Result,
	error,
) {
	var plan retraction
	hold, _, err := r.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return Result{}, fmt.Errorf("prompt: retract: %w", err)
	}
	view, live := r.deps.Settling.View(threadID)
	held := r.heldBy(view.Runner.ID)
	if !live {
		held = notHeld
	}
	_, _, err = r.deps.Ledger.Do(ctx, threadID, planInLedger(&plan, requestID, held))
	carrierLive := live && plan.carrier != "" && view.Runner.ID == plan.carrier
	retiring := err == nil && carrierLive && r.signal(ctx, view.Runner, plan)
	hold.Release()
	if err != nil {
		return Result{}, fmt.Errorf("prompt: retract: %w", err)
	}
	if !retiring {
		return plan.result, nil
	}
	if err := r.deps.Endings.EndMarked(ctx, view.Runner); err != nil {
		return Result{}, fmt.Errorf("prompt: retract: %w", err)
	}
	return plan.result, nil
}

func (r *Retractor) signal(
	ctx context.Context,
	carrier session.Runner,
	plan retraction,
) bool {
	if plan.result.State == OutcomeInterrupted && r.deps.Interrupts.Interrupt(ctx, carrier) {
		return false
	}
	return r.deps.Endings.MarkEnding(carrier, plan.cause)
}

func (r *Retractor) cliHolds(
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
		return r.deps.API.Connected(runnerID)
	}
	return false
}

func (r *Retractor) heldBy(
	runnerID string,
) func(prompt transcript.AliasLedgerPrompt) bool {
	return func(prompt transcript.AliasLedgerPrompt) bool {
		return r.cliHolds(runnerID, prompt)
	}
}

func notHeld(
	transcript.AliasLedgerPrompt,
) bool {
	return false
}

func planInLedger(
	plan *retraction,
	requestID string,
	held func(prompt transcript.AliasLedgerPrompt) bool,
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
		*plan, err = planRetraction(st, requestID, held)
		return plan.rows, err
	}
}
