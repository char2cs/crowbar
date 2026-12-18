package telemetrymap_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func shippedChannel(
	t *testing.T,
	id string,
) telemetrymap.TelemetryChannel {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), id, nil)
	require.NoError(t, err)
	return telemetrymap.NewTelemetryChannel(d)
}

func TestTelemetryChannel_CodexReportsNoUsageOnItsHooksChannel(t *testing.T) {
	codex := shippedChannel(t, "codex")

	assert.Equal(t, string(descriptor.ChannelAPI), codex.Carries())
	assert.True(t, codex.OnSurface("chat"))
	assert.False(t, codex.OnSurface("terminal"))
}

func TestTelemetryChannel_ClaudeReportsOnBothOfItsSurfaces(t *testing.T) {
	claude := shippedChannel(t, "claude")

	assert.Equal(t, string(descriptor.ChannelHooks), claude.Carries())
	assert.True(t, claude.OnSurface("chat"))
	assert.True(t, claude.OnSurface("terminal"))
}

func TestTelemetryChannel_TheDefaultLandingIsNotADecision(t *testing.T) {
	assert.True(t, shippedChannel(t, "codex").OnSurface(""))
	assert.True(t, shippedChannel(t, "claude").OnSurface(""))
}

func TestTelemetryChannel_Carries(t *testing.T) {
	tests := []struct {
		name string
		d    *descriptor.Descriptor
		want string
	}{
		{name: "no telemetry", d: &descriptor.Descriptor{}, want: ""},
		{name: "probe only", d: withProbe("json", nil), want: ""},
		{name: "callback block", d: withCallback(nil), want: "hooks"},
		{
			name: "telemetry event follows its transport",
			d: &descriptor.Descriptor{Events: map[string]descriptor.EventSpec{
				descriptor.HookTelemetry: {Transport: "api"},
			}},
			want: "api",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, telemetrymap.NewTelemetryChannel(test.d).Carries())
		})
	}
}
