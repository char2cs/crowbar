package prompt

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type retraction struct {
	result  RetractResult
	rows    []ledger.Row
	carrier string
	cause   string
}

func planRetraction(
	st ledger.State,
	requestID string,
	held func(ledger.Prompt) bool,
) (
	retraction,
	error,
) {
	prompt, ok := st.Receipt(requestID)
	if !ok {
		return retraction{}, fmt.Errorf("prompt %s: %w", requestID, problem.ErrNotFound)
	}
	if prompt.Status != ledger.PromptStatusPending {
		return planInterruption(st, prompt)
	}
	if held(prompt) {
		return retraction{}, ErrWithProvider
	}
	rows, err := ledger.Settle(st, func(pending ledger.Prompt) bool {
		return pending.RequestID == requestID
	}, ledger.ReasonRetracted)
	plan := retraction{result: RetractResult{State: OutcomeRetracted, Text: prompt.Text}, rows: rows}
	if prompt.Delivery == ledger.DeliveryRestart {
		plan.carrier, plan.cause = prompt.RunnerID, domain.AgentExitRetracted
	}
	return plan, err
}

func planInterruption(
	st ledger.State,
	prompt ledger.Prompt,
) (
	retraction,
	error,
) {
	turn, running := st.RunningTurn()
	if prompt.Status != ledger.PromptStatusDelivered || !running || turn.RequestID != prompt.RequestID {
		return retraction{}, fmt.Errorf("prompt %s is settled or its turn closed: %w", prompt.RequestID, problem.ErrConflict)
	}
	rows, err := ledger.Stopping(st)
	if err != nil {
		return retraction{}, err
	}
	rows = slices.DeleteFunc(rows, func(row ledger.Row) bool { return row.TurnID != turn.ID })
	ended, err := ledger.EndTurn(st, ledger.TurnStatusInterrupted, ledger.ReasonRetracted)
	return retraction{
		result:  RetractResult{State: OutcomeInterrupted, Text: prompt.Text},
		rows:    append(rows, ended...),
		carrier: turn.RunnerID,
		cause:   domain.AgentExitStopped,
	}, err
}
