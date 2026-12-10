package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestThreadTitles_RenameThreadStoresTheTitle(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, agent.NewThreadTitles(w.agent).RenameThread(t.Context(), "t1", "A title", "user"))

	record, err := agent.StagesOf(w.agent).Records.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "A title", record.Title)
}
