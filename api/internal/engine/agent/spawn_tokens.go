package agent

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
)

type spawnTokens struct {
	injector *mcpinject.Injector
}

func (s spawnTokens) MintRunner(
	runnerID string,
) string {
	token, err := s.injector.MintRunnerToken(runnerID)
	if err != nil {
		slog.Error("agent: mint runner token", "runner_id", runnerID, "err", err)
		return ""
	}
	return token
}

func (s spawnTokens) MintRelay(
	relayID string,
) string {
	token, err := s.injector.MintRelayToken(relayID)
	if err != nil {
		slog.Error("agent: mint relay token", "relay_id", relayID, "err", err)
		return ""
	}
	return token
}
