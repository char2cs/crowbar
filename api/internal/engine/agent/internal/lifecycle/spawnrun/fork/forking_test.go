package fork_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/spawnrunfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func forkRequest(
	prompt string,
) spawnflow.SpawnForkRequest {
	return spawnflow.SpawnForkRequest{
		RunnerID: "r1", ProviderID: "codex", ThreadID: "t1", SpaceID: "sp", Argv: []string{"codex"},
		PromptMessage: prompt, ArgvSelection: selection.Selection{Model: "argv"}, APISelection: selection.Selection{Model: "api"},
	}
}

func TestSpawnForkRunForksTheCLI(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	sessionID, carried, err := h.Fork.Run(context.Background(), forkRequest(""), nil)
	require.NoError(t, err)
	require.Equal(t, "term-1", sessionID)
	require.Equal(t, "argv", carried.Model)
}

func TestSpawnForkRunMissingCommand(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	h.Terminal.CreateErr = port.ErrTerminalCommandNotFound
	_, _, err := h.Fork.Run(context.Background(), forkRequest(""), nil)
	require.ErrorIs(t, err, port.ErrTerminalCommandNotFound)
	require.NotEmpty(t, h.Dirs.Reaped)
}

func TestSpawnForkRunAdoptsAnExistingConnection(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	h.Conns.Set("r1", connfix.NewConn(t))
	sessionID, carried, err := h.Fork.Run(context.Background(), forkRequest(""), nil)
	require.NoError(t, err)
	require.Empty(t, sessionID)
	require.Equal(t, "api", carried.Model)
	require.Empty(t, h.Terminal.Created)
}

func TestSpawnForkRunCarriesThePromptOverTheConnection(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	h.Conns.Set("r1", connfix.NewFailingConn(t))
	_, _, err := h.Fork.Run(context.Background(), forkRequest("hello"), nil)
	require.ErrorIs(t, err, spawnport.ErrSpawnPromptUndeliverable)
}

func TestSpawnForkRunAttachedCLICarriesThePrompt(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	_, _, err := h.Fork.Run(context.Background(), forkRequest("hello"), []string{"attach"})
	require.ErrorIs(t, err, spawnport.ErrSpawnPromptUndeliverable)
	require.Contains(t, h.Terminal.Terminate, "term-1")
}
