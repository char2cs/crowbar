package engine

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/internal/data"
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
		Config:  option.Config{Clock: system.NewClock(), Budget: system.NewClock()},
		Home:    h,
		Clock:   system.NewClock(),
		Budget:  system.NewClock(),
		Alarms:  broker.NewAlarm,
		Version: "test",
	}
}

func openThrough(
	t *testing.T,
	steps ...stack.Step,
) stack.Layers {
	t.Helper()
	base := []stack.Step{
		{Name: "adapter", Open: stack.Plain(data.OpenAdapter)},
		{Name: "bus", Open: stack.Plain(event.OpenBus)},
	}
	opened, err := stack.Open(t.Context(), testEnv(t), append(base, steps...))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, opened.Close(context.Background())) })
	return opened.Layers
}

func TestOpenWorkbench(t *testing.T) {
	built := openThrough(t, stack.Step{Name: "workbench", Open: stack.Plain(OpenWorkbench)})

	assert.NotNil(t, built.Bench.Terminal)
	assert.NotNil(t, built.Sessions)
}
