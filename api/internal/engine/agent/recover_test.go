package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecoverRun_LeavesAPendingThreadWithoutAnOpenCreateAlone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Recover().Run(t.Context()))

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "pending", got.State)
}

func TestRecoverRun_IsIdempotent(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Recover().Run(t.Context()))
	first, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	require.NoError(t, w.agent.Recover().Run(t.Context()))
	second, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)

	assert.Equal(t, first, second)
}
