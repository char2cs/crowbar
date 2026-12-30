package retractor

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type retraction struct {
	result  Result
	rows    []ledger.Row
	carrier string
	cause   string
}

func planRetraction(
	st ledger.State,
	requestID string,
	held func(modelprompt.Prompt) bool,
) (
	plan retraction,
	err error,
) {
	prompt, ok := st.Receipt(requestID)
	if !ok {
		return retraction{}, fmt.Errorf("prompt %s: %w", requestID, problem.ErrNotFound)
	}
	if prompt.Status != modelprompt.StatusPending {
		return planInterruption(st, prompt)
	}
	if held(prompt) {
		return retraction{}, submission.ErrWithProvider
	}
	rows, err := modelprompt.Settle(st, func(pending modelprompt.Prompt) bool {
		return pending.RequestID == requestID
	}, modelprompt.ReasonRetracted)
	plan = retraction{result: Result{State: OutcomeRetracted, Text: prompt.Text}, rows: rows}
	if prompt.Delivery == modelprompt.DeliveryRestart {
		plan.carrier, plan.cause = prompt.RunnerID, model.AgentExitRetracted
	}
	return plan, err
}

func planInterruption(
	st ledger.State,
	prompt modelprompt.Prompt,
) (
	retraction,
	error,
) {
	turn, running := st.RunningTurn()
	carriesPrompt := running && turn.RequestID == prompt.RequestID
	if prompt.Status != modelprompt.StatusDelivered || !carriesPrompt {
		return retraction{}, fmt.Errorf("prompt %s is settled or its turn closed: %w", prompt.RequestID, problem.ErrConflict)
	}
	rows, err := runner.Stopping(st, modelprompt.ReasonRetracted)
	if err != nil {
		return retraction{}, err
	}
	rows = slices.DeleteFunc(rows, func(row ledger.Row) bool { return row.TurnID != turn.ID })
	ended, err := modelprompt.EndTurn(st, modelprompt.TurnStatusInterrupted, modelprompt.ReasonRetracted)
	return retraction{
		result:  Result{State: OutcomeInterrupted, Text: prompt.Text},
		rows:    append(rows, ended...),
		carrier: turn.RunnerID,
		cause:   model.AgentExitStopped,
	}, err
}
