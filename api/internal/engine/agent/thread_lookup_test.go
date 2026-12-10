package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestThreadLookup_PresenceAndCwdFollowTheStoredRecord(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	owners := recordedOwners{threadID: "t1"}
	lookup := agent.NewRunnerLookup(w.agent, owners)

	present, found, err := lookup.RecordedRunner(t.Context(), "r9")

	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "t1", present.CurrentChatID)
}
