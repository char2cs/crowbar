package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"
)

func TestHookRoutes(t *testing.T) {
	tests := []struct {
		event string
		route string
	}{
		{event: "Stop", route: "turn_stop"},
		{event: "PreToolUse", route: "tool_pre"},
		{event: "statusLine", route: "telemetry"},
	}
	routes := testkit.HookRoutes()
	for _, tc := range tests {
		t.Run(tc.event, func(t *testing.T) {
			require.Equal(t, tc.route, routes[tc.event])
		})
	}
}
