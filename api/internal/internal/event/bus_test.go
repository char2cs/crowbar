package event

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/internal/data"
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
		Config: option.Config{Clock: system.NewClock(), Budget: system.NewClock()},
		Home:   h,
		Clock:  system.NewClock(),
	}
}

func openBus(
	t *testing.T,
	env stack.Env,
) *stack.Stack {
	t.Helper()
	opened, err := stack.Open(t.Context(), env, []stack.Step{
		{Name: "adapter", Open: stack.Plain(data.OpenAdapter)},
		{Name: "bus", Open: stack.Plain(OpenBus)},
	})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, opened.Close(context.Background())) })
	return opened
}

func TestOpenBus(t *testing.T) {
	opened := openBus(t, testEnv(t))

	assert.NotNil(t, opened.Layers.Bus)
}
