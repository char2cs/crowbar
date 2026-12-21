package turn

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/shell"
)

func SubagentScope(
	ev canonical.Event,
) string {
	if ev.Subagent == nil {
		return ""
	}
	return ev.Subagent.ID
}

func For(
	st modelledger.State,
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
	st modelledger.State,
) string {
	turn, _ := st.RunningTurn()
	return turn.ID
}

func StartsOn(
	st modelledger.State,
	runnerID string,
) bool {
	live, ok := st.LiveRunner()
	return ok && live.RunnerID == runnerID
}

func StopStatus(
	providerStatus string,
) ledger.TurnStatus {
	if providerStatus == "" || providerStatus == "completed" {
		return prompt.TurnStatusDone
	}
	return prompt.TurnStatusInterrupted
}

func mapPrompt(
	st modelledger.State,
	ev canonical.Event,
	src row.Source,
) (
	[]modelledger.Row,
	error,
) {
	if ev.Subagent != nil {
		return nil, nil
	}
	return OpenProviderTurn(st, ev.TurnID, src)
}

func MapPromptEvent(
	st modelledger.State,
	ev canonical.Event,
	src row.Source,
	_ payload.Refs,
) (
	rows []modelledger.Row,
	fx row.Effects,
	err error,
) {
	rows, err = mapPrompt(st, ev, src)
	if err == nil && ev.Subagent == nil {
		var ended []modelledger.Row
		ended, err = shell.PromptShellRows(st, ev.Shells)
		rows = append(rows, ended...)
	}
	if len(rows) > 0 && src.Prompt.Origin == ledger.OriginProvider {
		fx.Title = src.Prompt.Text
	}
	return rows, fx, err
}
