package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestReviveLauncher_ADormantThreadRevivesItsLastProvider(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	record := thread.Record{ID: "t1", ProviderID: claude}

	providerID, launch, err := agent.StagesOf(w.agent).Revive.Target(t.Context(), record, "")

	require.NoError(t, err)
	assert.True(t, launch)
	assert.Equal(t, claude, providerID)
}

func TestReviveLauncher_ALiveThreadWithNoStagedProviderLaunchesNothing(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(model.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))

	_, launch, err := stages.Revive.Target(t.Context(), thread.Record{ID: "t1", ProviderID: claude}, "")

	require.NoError(t, err)
	assert.False(t, launch)
}
