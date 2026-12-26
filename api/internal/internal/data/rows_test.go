package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func TestOpenRows(t *testing.T) {
	env := testEnv(t)
	built, shut, err := OpenAdapter(env, stack.Layers{})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, shut(context.Background())) })

	rows, err := OpenRows[agent.ChatTelemetry](built.Adapters.Store(adapter.Agents))

	require.NoError(t, err)
	assert.NotNil(t, rows)
}
