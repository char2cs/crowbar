package prompt_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

func TestPlanThenLaunchDeliveryStartsAProviderForAThreadWithNoLiveRunner(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)
	holds := threadhold.NewHolds(threadhold.NewLocks(), threadhold.NewParks())
	hold, _, err := holds.Acquire(t.Context(), threadID)
	require.NoError(t, err)
	defer hold.Release()
	selection := &domain.ChatSelection{Model: "m1"}

	planned, err := w.prompt.PlanDelivery(t.Context(), threadID, "claude")
	require.NoError(t, err)
	got, err := w.prompt.LaunchDelivery(
		t.Context(), hold, w.records.rows[threadID], requestA, "hello", selection, planned,
	)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	assert.Equal(t, selection, w.spawner.inputs[0].Selection)
	assert.Equal(t, got.RunnerID, w.spawner.inputs[0].RunnerID)
}

func TestPlanDeliveryOfADisabledProviderFails(t *testing.T) {
	w := newWorld(t, "claude")
	disabled := errors.New("provider disabled")
	w.providers.err = disabled

	_, err := w.prompt.PlanDelivery(t.Context(), threadID, "codex")

	require.ErrorIs(t, err, disabled)
}
