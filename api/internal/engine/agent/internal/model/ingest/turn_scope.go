package ingest

import (
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
)

func SubagentScope(
	ev canonical.Event,
) string {
	if ev.Subagent == nil {
		return ""
	}
	return ev.Subagent.ID
}

func TurnFor(
	st modelledger.State,
	src Source,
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
) ledgerturn.Status {
	if providerStatus == "" || providerStatus == "completed" {
		return prompt.TurnStatusDone
	}
	return prompt.TurnStatusInterrupted
}
