package migration

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSplitPaths(t *testing.T) {
	h := testutil.FixtureHome(t)

	assert.Equal(t, filepath.Join(h.State(), "events", "agent_chat.db"), sourcePath(h, "state/events/agent_chat.db"))
	assert.Equal(t, filepath.Join(h.Store(), agentsFile), targetPath(h, agentsFile))
	assert.Contains(t, splitSources(), "state/"+viewDBFile)
}
