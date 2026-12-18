package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestRunnerTurns_TurnRunnerOpensOnlyForALiveRunner(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(session.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))
	turns := agent.NewRunnerTurns(w.agent)
	var opened []string
	open := func(runner session.Runner) error {
		opened = append(opened, runner.ID)
		return nil
	}

	liveOpened, liveErr := turns.TurnRunner("r1", open)
	goneOpened, goneErr := turns.TurnRunner("r2", open)

	require.NoError(t, liveErr)
	require.NoError(t, goneErr)
	assert.True(t, liveOpened)
	assert.False(t, goneOpened)
	assert.Equal(t, []string{"r1"}, opened)
}
