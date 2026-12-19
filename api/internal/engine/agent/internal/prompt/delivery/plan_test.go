package delivery_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlanThenLaunchDeliveryStartsAProviderForAThreadWithNoLiveRunner(t *testing.T) {
	w := world.New(t, "claude")
	w.Live.Remove(world.RunnerOne)
	holds := threadhold.NewHolds(threadhold.NewLocks(), threadhold.NewParks())
	hold, _, err := holds.Acquire(t.Context(), world.ThreadID)
	require.NoError(t, err)
	defer hold.Release()
	selection := &domain.ChatSelection{Model: "m1"}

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

func TestPlanDeliveryOfADisabledProviderFails(t *testing.T) {
	w := world.New(t, "claude")
	disabled := errors.New("provider disabled")
	w.Providers.Err = disabled

	_, err := w.Prompt.PlanDelivery(t.Context(), world.ThreadID, "codex")

	require.ErrorIs(t, err, disabled)
}
