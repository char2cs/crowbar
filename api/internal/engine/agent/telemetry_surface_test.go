package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestFeedTelemetryOnSurface(t *testing.T) {
	tests := []struct {
		name    string
		surface string
		want    bool
	}{
		{name: "chat surface carries telemetry", surface: agent.SurfaceChat, want: true},
		{name: "terminal surface carries none", surface: agent.SurfaceTerminal, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			_, err := w.agent.Threads().Create(t.Context(), agent.ThreadSpec{
				ID: "t1", SpaceID: spaceID, Folder: folderKey, Prompt: "hello", ProviderID: "codex", Surface: tt.surface,
			})
			require.NoError(t, err)

			assert.Equal(t, tt.want, w.agent.Feed().TelemetryOnSurface(t.Context(), "t1"))
		})
	}
}
