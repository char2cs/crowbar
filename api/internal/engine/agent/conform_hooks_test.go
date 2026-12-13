package agent_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestConformHooks(t *testing.T) {
	runtime, err := agent.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, claude))
	require.NoError(t, err)
	tests := []struct {
		name      string
		payload   string
		wantError bool
	}{
		{"claude session start", `{"hook_event_name":"SessionStart","session_id":"s1","cwd":"/w"}`, false},
		{"not json", `not json`, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := runtime.Hooks.ParseHook("session_start", []byte(tc.payload))
			require.Equal(t, tc.wantError, err != nil)
		})
	}
}

func TestConformHooks_TelemetryWithoutACallbackIsRefused(t *testing.T) {
	runtime, err := agent.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, "hermes"))
	require.NoError(t, err)

	require.Error(t, runtime.Hooks.ParseTelemetry([]byte(`{}`), time.Time{}))
}
