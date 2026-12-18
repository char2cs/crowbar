package place

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSplitPaths(t *testing.T) {
	h := testutil.FixtureHome(t)

	assert.Equal(t, filepath.Join(h.State(), "events", "agent_chat.db"), Source(h, "state/events/agent_chat.db"))
	assert.Equal(t, filepath.Join(h.Store(), AgentsFile), Target(h, AgentsFile))
	assert.Contains(t, Sources(), "state/"+viewdb.File)
}
