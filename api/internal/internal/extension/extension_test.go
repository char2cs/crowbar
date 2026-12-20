package extension

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/internal/agent"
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
		Version:    "test",
		Clock:      system.NewClock(),
		Budget:     system.NewClock(),
		Logger:     slog.Default(),
	}
}

func beforeExtension() []stack.Step {
	return []stack.Step{
		{Name: "adapter", Open: stack.Plain(data.OpenAdapter)},
		{Name: "bus", Open: stack.Plain(event.OpenBus)},
		{Name: "repositories", Open: data.OpenRepositories},
		{Name: "workbench", Open: stack.Plain(engine.OpenWorkbench)},
		{Name: "registry", Open: stack.Plain(engine.OpenRegistry)},
		{Name: "toolset", Open: stack.Plain(engine.OpenToolset)},
		{Name: "agent", Open: agent.Open},
		{Name: "broker", Open: engine.OpenBroker},
		{Name: "wasm", Open: engine.OpenWasm},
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

func openExtension(
	t *testing.T,
	env stack.Env,
) *stack.Stack {
	t.Helper()
	return openSteps(t, env, append(beforeExtension(), stack.Step{Name: "extension", Open: Open}))
}

func TestOpen_BuildsTheExtensionHostAndItsStorage(t *testing.T) {
	built := openExtension(t, testEnv(t)).Layers

	assert.True(t, built.Extension != nil && built.Storage != nil)
}

func TestOpen_CreatesTheDecorationTables(t *testing.T) {
	built := openExtension(t, testEnv(t)).Layers

	snapshot, err := built.Extension.Decorations(context.Background(), "space")

	require.NoError(t, err)
	assert.Empty(t, snapshot)
}

func TestBindExtensionCrash(t *testing.T) {
	built := openExtension(t, testEnv(t)).Layers
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{"a well-formed id crashes without an error", "git", false},
		{"a malformed id is refused", "Not An Id", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var run func(ctx context.Context, id string) error
			bindExtensionCrash(func(bound func(ctx context.Context, id string) error) { run = bound }, built.Extension)
			require.NotNil(t, run)

			err := run(t.Context(), tt.id)

			assert.Equal(t, tt.wantErr, err != nil)
		})
	}
	bindExtensionCrash(nil, built.Extension)
}
