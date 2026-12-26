package ingest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
)

func TestRunnerSurface_ShowingNativeViewFollowsTheRunnersSurface(t *testing.T) {
	surfaces := presence.NewSurfaces()
	surface := ingest.NewRunnerSurface(surfaces)

	before := surface.ShowingNativeView("r1")
	surfaces.Set("r1", model.SurfaceTerminal)
	after := surface.ShowingNativeView("r1")

	assert.False(t, before)
	assert.True(t, after)
}
