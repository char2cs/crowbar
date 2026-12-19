package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestFeedStages_AThreadWithoutAncestorsHasNoHandoffContext(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	got, err := agent.StagesOf(w.agent).Handoff.ThreadContext(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, got)
}
