package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func subagentScope(
	ev model.CanonicalEvent,
) string {
	if ev.Subagent == nil {
		return ""
	}
	return ev.Subagent.ID
}

func turnFor(
	st ledger.State,
	src RowSource,
	scope string,
	providerTurnID string,
) (
	string,
	bool,
) {
	if id, ok := st.ScopeTurn(scope); ok && scope != "" {
		return id, true
	}
	if id, ok := st.ProviderTurn(providerTurnID); ok {
		return id, true
	}
	if id, ok := st.RunnerTurn(src.RunnerID); ok {
		return id, true
	}
	last, ok := st.LastTurn()
	return last.ID, ok
}

func runningTurn(
	st ledger.State,
) string {
	turn, _ := st.RunningTurn()
	return turn.ID
}

func startsOn(
	st ledger.State,
	runnerID string,
) bool {
	live, ok := st.LiveRunner()
	return ok && live.RunnerID == runnerID
}

func stopStatus(
	providerStatus string,
) ledger.TurnStatus {
	if providerStatus == "" || providerStatus == "completed" {
		return ledger.TurnStatusDone
	}
	return ledger.TurnStatusInterrupted
}

func mapPrompt(
	st ledger.State,
	ev model.CanonicalEvent,
	src RowSource,
) (
	[]ledger.Row,
	error,
) {
	if ev.Subagent != nil {
		return nil, nil
	}
	return openProviderTurn(st, ev.TurnID, src)
}

func mapPromptEvent(
	st ledger.State,
	ev model.CanonicalEvent,
	src RowSource,
	_ PayloadRefs,
) (
	rows []ledger.Row,
	fx RowEffects,
	err error,
) {
	rows, err = mapPrompt(st, ev, src)
	if err == nil && ev.Subagent == nil {
		var ended []ledger.Row
		ended, err = promptShellRows(st, ev.Shells)
		rows = append(rows, ended...)
	}
	if len(rows) > 0 && src.Prompt.Origin == ledger.OriginProvider {
		fx.Title = src.Prompt.Text
	}
	return rows, fx, err
}
