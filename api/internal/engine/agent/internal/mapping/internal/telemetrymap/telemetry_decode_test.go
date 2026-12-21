package telemetrymap_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestTelemetryDecode_PayloadShapes(t *testing.T) {
	d := withCallback(map[string]string{descriptor.FactModelID: "model.id"})
	tests := []struct {
		name string
		raw  string
		want *telemetry.Identity
	}{
		{name: "object payload", raw: `{"model":{"id":"m-1"}}`, want: &telemetry.Identity{ID: "m-1"}},
		{name: "empty payload", raw: ``},
		{name: "null payload", raw: `null`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseCallback(t, d, test.raw, descriptor.ChannelHooks)

			require.NoError(t, err)
			assert.Equal(t, test.want, got.Model)
		})
	}
}

func TestTelemetryDecode_RejectsPayloadsThatAreNotAnObject(t *testing.T) {
	d := withCallback(map[string]string{descriptor.FactModelID: "model.id"})
	for _, raw := range []string{`[1]`, `{oops`} {
		t.Run(raw, func(t *testing.T) {
			_, err := parseCallback(t, d, raw, descriptor.ChannelHooks)

			require.Error(t, err)
		})
	}
}
