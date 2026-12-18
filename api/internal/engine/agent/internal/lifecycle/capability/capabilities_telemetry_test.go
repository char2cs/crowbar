package capability_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type fakeCapabilityChannels struct {
	onSurface map[string]bool
}

func (c fakeCapabilityChannels) TelemetryOnSurface(
	_ *spawn.AliasDescriptor,
	surface string,
) bool {
	return c.onSurface[surface]
}

func TestCapabilitiesTelemetryTelemetryOnChatSurface(t *testing.T) {
	channels := fakeCapabilityChannels{onSurface: map[string]bool{"chat": true, "terminal": false}}
	tests := []struct {
		name     string
		surface  string
		threadID string
		want     bool
	}{
		{name: "surface carries telemetry", surface: "chat", threadID: "t1", want: true},
		{name: "surface does not carry telemetry", surface: "terminal", threadID: "t1", want: false},
		{name: "unresolvable thread keeps the gauge", surface: "terminal", threadID: "nope", want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			telemetry := capability.NewCapabilitiesTelemetry(capabilityfix.NewCapabilities(tc.surface, &spawn.AliasDescriptor{}), channels)
			require.Equal(t, tc.want, telemetry.TelemetryOnChatSurface(context.Background(), tc.threadID))
		})
	}
}
