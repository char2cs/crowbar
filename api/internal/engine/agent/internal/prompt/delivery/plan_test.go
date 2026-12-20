package delivery_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/char2cs/crowbar/api/internal/domain/chat"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestPlanThenLaunchDeliveryStartsAProviderForAThreadWithNoLiveRunner(t *testing.T) {
	w := world.New(t, "claude")
	w.Live.Remove(world.RunnerOne)
	holds := lease.NewHolds(lease.NewLocks(), lease.NewParks())
	hold, _, err := holds.Acquire(t.Context(), world.ThreadID)
	require.NoError(t, err)
	defer hold.Release()
	selection := &chat.Selection{Model: "m1"}

	planned, err := w.Prompt.PlanDelivery(t.Context(), world.ThreadID, "claude")
	require.NoError(t, err)
	got, err := w.Prompt.LaunchDelivery(
		t.Context(), hold, w.Records.Rows[world.ThreadID], world.RequestA, "hello", selection, planned,
	)

	require.NoError(t, err)
	require.Len(t, w.Spawner.Inputs, 1)
	assert.Equal(t, selection, w.Spawner.Inputs[0].Selection)
	assert.Equal(t, got.RunnerID, w.Spawner.Inputs[0].RunnerID)
}
