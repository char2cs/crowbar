package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestThreadContexts_AThreadWithoutAncestorsHasNoContext(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	got, err := agent.NewThreadContexts(w.agent).Context(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, got)
}
