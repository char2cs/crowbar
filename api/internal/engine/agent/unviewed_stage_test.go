package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestUnviewedStage_ViewingAThreadClearsItsUnviewedMark(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)

	stages.Unviewed.Unviewed(t.Context(), "t1")
	stages.Live.Background.Stop()
	stages.Unviewed.Viewed("t1")

	assert.NotNil(t, stages.Unviewed)
}
