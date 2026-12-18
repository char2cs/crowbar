package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestThreadSettings_CommitStoresTheSelectionAndMoveSwitchesTheSurface(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	settings := agent.NewThreadSettings(w.agent)

	require.NoError(t, settings.Commit(t.Context(), "t1", "sonnet", "high"))
	require.NoError(t, settings.Move(t.Context(), "t1", string(session.SurfaceTerminal)))

	record, err := agent.StagesOf(w.agent).Records.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "sonnet", record.Model)
	assert.Equal(t, "high", record.Effort)
	assert.Equal(t, session.SurfaceTerminal, record.Surface)
}
