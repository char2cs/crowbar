package turn

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/shell"
)

func SubagentScope(
	ev model.CanonicalEvent,
) string {
	if ev.Subagent == nil {
		return ""
	}
	return ev.Subagent.ID
}

func For(
	st ledger.State,
	src row.Source,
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

func RunningTurn(
	st ledger.State,
) string {
	turn, _ := st.RunningTurn()
	return turn.ID
}

func StartsOn(
	st ledger.State,
	runnerID string,
) bool {
	live, ok := st.LiveRunner()
	return ok && live.RunnerID == runnerID
}

func StopStatus(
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
	src row.Source,
) (
	[]ledger.Row,
	error,
) {
	if ev.Subagent != nil {
		return nil, nil
	}
	return OpenProviderTurn(st, ev.TurnID, src)
}

func MapPromptEvent(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
	_ payload.Refs,
) (
	rows []ledger.Row,
	fx row.Effects,
	err error,
) {
	rows, err = mapPrompt(st, ev, src)
	if err == nil && ev.Subagent == nil {
		var ended []ledger.Row
		ended, err = shell.PromptShellRows(st, ev.Shells)
		rows = append(rows, ended...)
	}
	if len(rows) > 0 && src.Prompt.Origin == ledger.OriginProvider {
		fx.Title = src.Prompt.Text
	}
	return rows, fx, err
}
