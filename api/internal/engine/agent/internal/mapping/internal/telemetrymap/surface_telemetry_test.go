package telemetrymap_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
)

var _ capability.CapabilitiesChannels = telemetrymap.SurfaceTelemetry(telemetrymap.TelemetryOnSurface)

func TestSurfaceTelemetry_TelemetryOnSurface(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		surface  string
		want     bool
	}{
		{name: "codex chat carries it", provider: "codex", surface: "chat", want: true},
		{name: "codex terminal does not", provider: "codex", surface: "terminal", want: false},
		{name: "claude terminal carries it", provider: "claude", surface: "terminal", want: true},
		{name: "no surface is no decision", provider: "codex", surface: "", want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d, err := descriptor.New("").Get(t.Context(), tc.provider, nil)
			require.NoError(t, err)

			assert.Equal(t, tc.want, telemetrymap.SurfaceTelemetry(telemetrymap.TelemetryOnSurface).TelemetryOnSurface(d, tc.surface))
		})
	}
}
