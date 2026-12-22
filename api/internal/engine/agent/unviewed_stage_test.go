package agent_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/domain/permission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestUnviewedStage_UnviewedThreadAtRestHasItsRunnerEnded(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: permission.PermissionLevels()[2],
	}))

	stages.Unviewed.Unviewed(t.Context(), "t1")

	assert.Eventually(t, func() bool {
		view, live := stages.Live.Table.View("t1")
		return !live || view.Exiting
	}, 5*time.Second, time.Millisecond)
}
