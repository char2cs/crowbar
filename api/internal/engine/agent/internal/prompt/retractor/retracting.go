package retractor

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type retracting struct {
	deps Deps
}

func New(
	deps Deps,
) Retractor {
	return &retracting{deps: deps}
}

func (r *retracting) Retract(
	ctx context.Context,
	threadID string,
	requestID string,
	takeBack string,
) (
	Result,
	error,
) {
	taken, out, err := r.takeOut(ctx, threadID, requestID, takeBack)
	if out || err != nil {
		return taken, err
	}
	var plan retraction
	hold, _, err := r.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return Result{}, fmt.Errorf("prompt: retract: %w", err)
	}
	view, live := r.deps.View(threadID)
	held := r.heldBy(view.Runner.ID)
	if !live {
		held = notHeld
	}
	_, _, err = r.deps.Ledger.Do(ctx, threadID, planInLedger(&plan, request{requestID: requestID, id: takeBack}, held))
	carrierLive := live && plan.carrier != "" && view.Runner.ID == plan.carrier
	retiring := err == nil && carrierLive && r.signal(ctx, view.Runner, plan)
	hold.Release()
	if err != nil {
		return Result{}, fmt.Errorf("prompt: retract: %w", err)
	}
	if !retiring {
		return plan.result, nil
	}
	if err := r.deps.EndMarked(ctx, view.Runner); err != nil {
		return Result{}, fmt.Errorf("prompt: retract: %w", err)
	}
	return plan.result, nil
}

func (r *retracting) Unqueue(
	ctx context.Context,
	threadID string,
	requestID string,
	takeBack string,
) (
	Result,
	error,
) {
	taken, out, err := r.takeOut(ctx, threadID, requestID, takeBack)
	if out || err != nil {
		return taken, err
	}
	hold, _, err := r.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return Result{}, fmt.Errorf("prompt: unqueue: %w", err)
	}
	defer hold.Release()
	_, _, err = r.deps.Ledger.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		if _, sent := st.Receipt(requestID); sent {
			return nil, submission.ErrWithProvider
		}
		return queue.Withdraw(requestID, takeBack)
	})
	if err != nil {
		return Result{}, fmt.Errorf("prompt: unqueue %s: %w", requestID, err)
	}
	return Result{State: OutcomeRetracted}, nil
}

func (r *retracting) takeOut(
	ctx context.Context,
	threadID string,
	requestID string,
	takeBack string,
) (
	taken Result,
	out bool,
	err error,
) {
	if _, err = r.deps.Record(ctx, threadID); err != nil {
		return Result{}, false, fmt.Errorf("prompt: retract: thread: %w", err)
	}
	_, _, err = r.deps.Ledger.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		if taken, out = alreadyTaken(st, requestID, takeBack); out {
			return nil, nil
		}
		if st.Queue().IsWithdrawn(requestID) {
			return nil, fmt.Errorf("%s was taken out before: %w", requestID, problem.ErrConflict)
		}
		var message queue.Message
		if message, out = st.Queue().Of(requestID); !out {
			return nil, nil
		}
		taken = Result{State: OutcomeRetracted, Text: message.Text}
		return queue.Withdraw(requestID, takeBack)
	})
	if err != nil {
		return Result{}, false, fmt.Errorf("prompt: retract: %w", err)
	}
	return taken, out, nil
}

func (r *retracting) signal(
	ctx context.Context,
	carrier model.Runner,
	plan retraction,
) bool {
	if plan.result.State == OutcomeInterrupted && r.deps.Interrupt(ctx, carrier) {
		return false
	}
	return r.deps.MarkEnding(carrier, plan.cause)
}

func (r *retracting) cliHolds(
	runnerID string,
	prompt modelprompt.Prompt,
) bool {
	if prompt.RunnerID != runnerID {
		return false
	}
	switch prompt.Delivery {
	case modelprompt.DeliveryAPI, modelprompt.DeliveryType:
		return true
	case modelprompt.DeliveryRestart:
		return r.deps.Connected(runnerID)
	}
	return false
}

func (r *retracting) heldBy(
	runnerID string,
) func(prompt modelprompt.Prompt) bool {
	return func(prompt modelprompt.Prompt) bool {
		return r.cliHolds(runnerID, prompt)
	}
}

func notHeld(
	modelprompt.Prompt,
) bool {
	return false
}

func planInLedger(
	plan *retraction,
	asked request,
	held func(prompt modelprompt.Prompt) bool,
) func(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	return func(
		st ledger.State,
	) (
		rows []ledger.Row,
		err error,
	) {
		*plan, err = planRetraction(st, asked, held)
		return plan.rows, err
	}
}

func alreadyTaken(
	st ledger.State,
	requestID string,
	takeBack string,
) (
	Result,
	bool,
) {
	outcome := st.Outcome(requestID)
	isSame := takeBack != "" && outcome.TakeBack == takeBack
	if outcome.State != modelprompt.FateRetracted || !isSame {
		return Result{}, false
	}
	if withdrawn, queued := st.Queue().Withdrawn(requestID); queued {
		return Result{State: OutcomeRetracted, Text: withdrawn.Text}, true
	}
	receipt, _ := st.Receipt(requestID)
	if receipt.Interrupted {
		return Result{State: OutcomeInterrupted, Text: receipt.Text}, true
	}
	return Result{State: OutcomeRetracted, Text: receipt.Text}, true
}
