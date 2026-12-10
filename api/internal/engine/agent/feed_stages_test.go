package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestFeedStages_TelemetryRetractionsReachTheFanoutSubscribers(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)
	events := stages.Fanout.Subscribe()

	stages.Frames.TelemetryGone("t1")

	event := <-events
	require.NotNil(t, event.Telemetry)
	assert.Equal(t, "t1", event.Telemetry.ThreadID)
	assert.Nil(t, event.Telemetry.Report)
}

func TestFeedStages_AThreadWithoutAncestorsHasNoHandoffContext(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	got, err := agent.StagesOf(w.agent).Handoff.ThreadContext(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, got)
}
