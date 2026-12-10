package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestSnapshotStage_AThreadSnapshotCarriesItsRecord(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	got, err := agent.StagesOf(w.agent).Snapshot.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "t1", got.Record.ID)
}
