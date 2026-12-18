package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func TestRunnerSurface_ShowingNativeViewFollowsTheRunnersSurface(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)
	surface := agent.NewRunnerSurface(w.agent)

	before := surface.ShowingNativeView("r1")
	stages.Live.Surfaces.Set("r1", record.SurfaceTerminal)
	after := surface.ShowingNativeView("r1")

	assert.False(t, before)
	assert.True(t, after)
}
