package agent

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/internal/data"
	"github.com/char2cs/crowbar/api/internal/internal/engine"
	"github.com/char2cs/crowbar/api/internal/internal/event"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
	"github.com/char2cs/crowbar/api/internal/option"
)

func testEnv(
	t *testing.T,
) stack.Env {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	return stack.Env{
		Config:     option.Config{Clock: system.NewClock(), Budget: system.NewClock()},
		Home:       h,
		Address:    "unix://" + h.Socket(),
		CrowbarBin: "/bin/crowbar",
		Clock:      system.NewClock(),
		Logger:     slog.Default(),
	}
}

func beforeAgent() []stack.Step {
	return []stack.Step{
		{Name: "adapter", Open: stack.Plain(data.OpenAdapter)},
		{Name: "bus", Open: stack.Plain(event.OpenBus)},
		{Name: "repositories", Open: data.OpenRepositories},
		{Name: "workbench", Open: stack.Plain(engine.OpenWorkbench)},
		{Name: "registry", Open: stack.Plain(engine.OpenRegistry)},
		{Name: "toolset", Open: stack.Plain(engine.OpenToolset)},
	}
}

func openSteps(
	t *testing.T,
	env stack.Env,
	steps []stack.Step,
) *stack.Stack {
	t.Helper()
	opened, err := stack.Open(t.Context(), env, steps)
	require.NoError(t, err)
	t.Cleanup(func() { _ = opened.Close(context.Background()) })
	return opened
}

func openAgent(
	t *testing.T,
	env stack.Env,
) *stack.Stack {
	t.Helper()
	return openSteps(t, env, append(beforeAgent(), stack.Step{Name: "agent", Open: Open}))
}

func TestOpen_BuildsTheAgentEngine(t *testing.T) {
	opened := openAgent(t, testEnv(t))

	assert.NotNil(t, opened.Layers.Agent)
}

func TestOpen_LogsTheFindingsOfABlockedDescriptorOverride(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	e := testEnv(t)
	dir := filepath.Join(e.Home.Root(), "descriptors")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "hermes.yaml"), []byte("id: hermes\nruntime: [unterminated\n"), 0o600))

	require.NoError(t, openAgent(t, e).Close(context.Background()))

	assert.Contains(t, logs.String(), "descriptor override refused")
	assert.Contains(t, logs.String(), "provider=hermes")
}
