package retract

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type retraction struct {
	result  Result
	rows    []transcript.AliasLedgerRow
	carrier string
	cause   string
}

func planRetraction(
	st transcript.AliasLedgerState,
	requestID string,
	held func(transcript.AliasLedgerPrompt) bool,
) (
	plan retraction,
	err error,
) {
	prompt, ok := st.Receipt(requestID)
	if !ok {
		return retraction{}, fmt.Errorf("prompt %s: %w", requestID, problem.ErrNotFound)
	}
	if prompt.Status != transcript.LedgerPromptStatusPending {
		return planInterruption(st, prompt)
	}
	if held(prompt) {
		return retraction{}, refusal.ErrWithProvider
	}
	rows, err := transcript.LedgerSettle(st, func(pending transcript.AliasLedgerPrompt) bool {
		return pending.RequestID == requestID
	}, transcript.LedgerReasonRetracted)
	plan = retraction{result: Result{State: OutcomeRetracted, Text: prompt.Text}, rows: rows}
	if prompt.Delivery == transcript.LedgerDeliveryRestart {
		plan.carrier, plan.cause = prompt.RunnerID, exit.Retracted
	}
	return plan, err
}

func planInterruption(
	st transcript.AliasLedgerState,
	prompt transcript.AliasLedgerPrompt,
) (
	retraction,
	error,
) {
	turn, running := st.RunningTurn()
	carriesPrompt := running && turn.RequestID == prompt.RequestID
	if prompt.Status != transcript.LedgerPromptStatusDelivered || !carriesPrompt {
		return retraction{}, fmt.Errorf("prompt %s is settled or its turn closed: %w", prompt.RequestID, problem.ErrConflict)
	}
	rows, err := transcript.LedgerStopping(st)
	if err != nil {
		return retraction{}, err
	}
	rows = slices.DeleteFunc(rows, func(row transcript.AliasLedgerRow) bool { return row.TurnID != turn.ID })
	ended, err := transcript.LedgerEndTurn(st, transcript.LedgerTurnStatusInterrupted, transcript.LedgerReasonRetracted)
	return retraction{
		result:  Result{State: OutcomeInterrupted, Text: prompt.Text},
		rows:    append(rows, ended...),
		carrier: turn.RunnerID,
		cause:   exit.Stopped,
	}, err
}
