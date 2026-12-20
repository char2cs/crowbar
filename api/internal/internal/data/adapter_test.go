package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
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

func TestOpenAdapter(t *testing.T) {
	tests := []struct {
		name string
		hook func(string)
	}{
		{name: "builds the stores", hook: nil},
		{name: "builds the stores with a commit hook", hook: func(string) {}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := testEnv(t)
			env.Config.CommitHook = tt.hook

			out, shut, err := OpenAdapter(env, stack.Layers{})

			require.NoError(t, err)
			assert.NotNil(t, out.Adapters)
			assert.NoError(t, shut(context.Background()))
		})
	}
}

func TestCommitHookOptions(t *testing.T) {
	assert.Empty(t, commitHookOptions(nil))
	assert.Len(t, commitHookOptions(func(string) {}), 1)
}
