package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestSnapshotTouch_TouchingAThreadRepublishesItsSnapshot(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	touch := agent.NewSnapshotTouch(w.agent)

	touch.Touch(t.Context(), "t1")
	touch.Publish("t1", terminal.Wait{})

	got, err := stages.Snapshot.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "t1", got.Record.ID)
}
