package session_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func TestSessionStages_ASessionStartWithoutASessionIDChangesNothing(t *testing.T) {
	history := &memoryLedger{}
	sessions := session.NewResumeSessions(
		history, nil, table.NewTable[runnerexit.Exit](), presence.NewBackground(), &endings{}, nil, nil, nil,
	)

	err := sessions.HandleSessionStart(t.Context(), model.Runner{ID: "r1", ProviderID: "claude"}, canonical.Event{})

	require.NoError(t, err)
	assert.Empty(t, history.rows)
}
