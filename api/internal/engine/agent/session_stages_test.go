package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestSessionStages_ASessionStartWithoutASessionIDChangesNothing(t *testing.T) {
	w := newWorld(t)

	err := agent.StagesOf(w.agent).Sessions.HandleSessionStart(t.Context(), session.Runner{ID: "r1", ProviderID: claude}, canonical.Event{})

	require.NoError(t, err)
	assert.Empty(t, w.ledger.rows["t1"])
}
