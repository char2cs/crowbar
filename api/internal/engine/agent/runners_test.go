package agent_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
)

const mcpServer = "crw"

var (
	_ mcp.DispatchRunners = (*agent.Runners)(nil)
	_ hook.Runners        = (*agent.Runners)(nil)
)

func (w world) injectedRunnerToken(
	t *testing.T,
	runnerID string,
) string {
	t.Helper()
	dir := t.TempDir()
	_, err := agent.StagesOf(w.agent).Injector.Inject(t.Context(), mcpinject.Request{
		RunnerID: runnerID, ProviderID: claude, TmpDir: dir, CrowbarBin: "crowbar", CrowbarHome: w.home, DaemonHost: "127.0.0.1:7777",
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join(dir, "mcp.json"))
	require.NoError(t, err)
	var config struct {
		Servers map[string]struct {
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	require.NoError(t, json.Unmarshal(raw, &config))
	return strings.TrimPrefix(config.Servers[mcpServer].Headers["Authorization"], "Bearer ")
}

func (w world) injectedRelayToken(
	t *testing.T,
	relayID string,
) string {
	t.Helper()
	dir := t.TempDir()
	_, err := agent.StagesOf(w.agent).Injector.Inject(t.Context(), mcpinject.Request{
		RunnerID: "r1", ProviderID: "hermes", RelayID: relayID, RelayDir: dir, TmpDir: dir, CrowbarBin: "crowbar", CrowbarHome: w.home, DaemonHost: "127.0.0.1:7777",
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join(dir, relayID+".token"))
	require.NoError(t, err)
	return string(raw)
}

func TestRunnersVerify_NamesTheThreadSpaceAndProviderOfALiveRunner(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	require.NoError(t, agent.StagesOf(w.agent).Live.Table.Add(model.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))

	caller, err := w.agent.Runners().Verify(t.Context(), w.injectedRunnerToken(t, "r1"), mcpServer)

	require.NoError(t, err)
	assert.Equal(t, agent.Caller{ThreadID: "t1", SpaceID: spaceID, ProviderID: claude}, caller)
}

func TestRunnersVerify_RefusesWhatItCannotAttribute(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	tests := []struct {
		name  string
		token string
		want  error
	}{
		{"a token nobody minted", "bad", agent.ErrUnauthorized},
		{"a token of a runner that never started", w.injectedRunnerToken(t, "r-unknown"), agent.ErrUnknownRunner},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := w.agent.Runners().Verify(t.Context(), tc.token, mcpServer)

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRunnersVerifyHook(t *testing.T) {
	w := newWorld(t)
	minted, err := agent.StagesOf(w.agent).Injector.MintRunnerToken("r1")
	require.NoError(t, err)
	other, err := agent.StagesOf(w.agent).Injector.MintRunnerToken("r2")
	require.NoError(t, err)
	tests := []struct {
		name   string
		token  string
		runner string
		want   error
	}{
		{"the runner's own token needs no injected server", minted, "r1", nil},
		{"another runner's token", other, "r1", agent.ErrUnauthorized},
		{"a malformed token", "bad", "r1", agent.ErrUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := w.agent.Runners().VerifyHook(tc.token, tc.runner)

			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRunnersRefusalsAreProblems(t *testing.T) {
	w := newWorld(t)
	minted, err := agent.StagesOf(w.agent).Injector.MintRunnerToken("r1")
	require.NoError(t, err)
	tests := []struct {
		name  string
		token string
		want  error
	}{
		{"a token nobody minted", "bad", problem.ErrUnauthorized},
		{"a server the token was not injected for", minted, problem.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := w.agent.Runners().Verify(t.Context(), tc.token, mcpServer)

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRunnersVerifyRelay_RefusesWhatItCannotAttribute(t *testing.T) {
	w := newWorld(t)
	tests := []struct {
		name  string
		token string
		want  error
	}{
		{"a token nobody minted", "bad", agent.ErrUnauthorized},
		{"a relay no thread owns", w.injectedRelayToken(t, "relay-1"), agent.ErrUnknownRunner},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := w.agent.Runners().VerifyRelay(t.Context(), tc.token, mcpServer)

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRunnersHook_RefusesARunnerItDoesNotKnow(t *testing.T) {
	w := newWorld(t)

	_, err := w.agent.Runners().Hook(t.Context(), "r-unknown", claude, "SessionStart", []byte("{}"), agent.ChannelHooks)

	assert.ErrorIs(t, err, agent.ErrUnknownRunner)
}

func TestRunnersDeadLetterCount_ReadsTheLedgersRefusals(t *testing.T) {
	w := newWorld(t)
	for _, reason := range []string{"unknown_runner", "unmappable"} {
		require.NoError(t, w.letters.DeadLetter(t.Context(), deadletter.Letter{Reason: reason}))
	}

	count, err := w.agent.Runners().DeadLetterCount(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 2, count)
}
