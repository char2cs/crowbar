package migrate

import (
	"context"
	"log/slog"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/internal/agent"
	"github.com/char2cs/crowbar/api/internal/internal/data"
	"github.com/char2cs/crowbar/api/internal/internal/engine"
	"github.com/char2cs/crowbar/api/internal/internal/event"
	"github.com/char2cs/crowbar/api/internal/internal/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func openThroughExtension(
	t *testing.T,
) (
	env stack.Env,
	built stack.Layers,
) {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	env = stack.Env{
		Config:     option.Config{Clock: system.NewClock(), Budget: system.NewClock()},
		Home:       h,
		Address:    "unix://" + h.Socket(),
		CrowbarBin: "/bin/crowbar",
		Version:    "test",
		Clock:      system.NewClock(),
		Budget:     system.NewClock(),
		Alarms:     broker.NewAlarm,
		Logger:     slog.Default(),
		Migration:  migratetest.NoPostOpen(),
	}
	opened, err := stack.Open(t.Context(), env, []stack.Step{
		{Name: "adapter", Open: stack.Plain(data.OpenAdapter)},
		{Name: "bus", Open: stack.Plain(event.OpenBus)},
		{Name: "repositories", Open: data.OpenRepositories},
		{Name: "workbench", Open: stack.Plain(engine.OpenWorkbench)},
		{Name: "registry", Open: stack.Plain(engine.OpenRegistry)},
		{Name: "toolset", Open: stack.Plain(engine.OpenToolset)},
		{Name: "agent", Open: agent.Open},
		{Name: "broker", Open: engine.OpenBroker},
		{Name: "wasm", Open: engine.OpenWasm},
		{Name: "extension", Open: extension.Open},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = opened.Close(context.Background()) })
	return env, opened.Layers
}

func TestImportArgs_WireEverySession(t *testing.T) {
	env, built := openThroughExtension(t)

	args := importArgs(env, built)

	assert.NotNil(t, args.Spaces)
	assert.NotNil(t, args.Folders)
	assert.NotNil(t, args.Threads)
	assert.NotNil(t, args.Pending)
	assert.NotNil(t, args.Drop)
	assert.NotNil(t, args.Handoff)
	assert.NotNil(t, args.Terminals)
	assert.NotNil(t, args.Moves)
	assert.NotNil(t, args.Clock)
}

func TestOpen_RunsThePostOpenImport(t *testing.T) {
	env, built := openThroughExtension(t)

	out, shut, err := Open(t.Context(), env, built)

	require.NoError(t, err)
	assert.Equal(t, built, out)
	assert.Nil(t, shut)
}
