package lifecycle_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

func forkRequest(
	prompt string,
) lifecycle.SpawnForkRequest {
	return lifecycle.SpawnForkRequest{
		RunnerID: "r1", ProviderID: "codex", ThreadID: "t1", SpaceID: "sp", Argv: []string{"codex"},
		PromptMessage: prompt, ArgvSelection: selection.Selection{Model: "argv"}, APISelection: selection.Selection{Model: "api"},
	}
}

func TestSpawnForkRunForksTheCLI(t *testing.T) {
	h := newSpawnHarness(t)
	sessionID, carried, err := h.fork.Run(context.Background(), forkRequest(""), nil)
	require.NoError(t, err)
	require.Equal(t, "term-1", sessionID)
	require.Equal(t, "argv", carried.Model)
}

func TestSpawnForkRunMissingCommand(t *testing.T) {
	h := newSpawnHarness(t)
	h.terminal.createErr = port.ErrTerminalCommandNotFound
	_, _, err := h.fork.Run(context.Background(), forkRequest(""), nil)
	require.ErrorIs(t, err, port.ErrTerminalCommandNotFound)
	require.NotEmpty(t, h.dirs.reaped)
}

func TestSpawnForkRunAdoptsAnExistingConnection(t *testing.T) {
	h := newSpawnHarness(t)
	h.conns.Set("r1", newConn(t))
	sessionID, carried, err := h.fork.Run(context.Background(), forkRequest(""), nil)
	require.NoError(t, err)
	require.Empty(t, sessionID)
	require.Equal(t, "api", carried.Model)
	require.Empty(t, h.terminal.created)
}

func TestSpawnForkRunCarriesThePromptOverTheConnection(t *testing.T) {
	h := newSpawnHarness(t)
	h.conns.Set("r1", newFailingConn(t))
	_, _, err := h.fork.Run(context.Background(), forkRequest("hello"), nil)
	require.ErrorIs(t, err, lifecycle.ErrSpawnPromptUndeliverable)
}

func TestSpawnForkRunAttachedCLICarriesThePrompt(t *testing.T) {
	h := newSpawnHarness(t)
	_, _, err := h.fork.Run(context.Background(), forkRequest("hello"), []string{"attach"})
	require.ErrorIs(t, err, lifecycle.ErrSpawnPromptUndeliverable)
	require.Contains(t, h.terminal.terminate, "term-1")
}
