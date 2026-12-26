package ingest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func TestRunnerTurns_TurnRunnerOpensOnlyForALiveRunner(t *testing.T) {
	live := table.NewTable[runnerexit.Exit]()
	require.NoError(t, live.Add(model.Runner{ID: "r1", ProviderID: "claude", CurrentChatID: "t1"}))
	turns := ingest.NewRunnerTurns(live, nil)
	var opened []string
	open := func(runner model.Runner) error {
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
