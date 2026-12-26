package telemetry_test

import (
	"testing"

	modeltelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

func TestTelemetry_Empty(t *testing.T) {
	used := 10
	cases := []struct {
		name      string
		telemetry modeltelemetry.Telemetry
		want      bool
	}{
		{name: "nothing observed", telemetry: modeltelemetry.Telemetry{}, want: true},
		{name: "context observed", telemetry: modeltelemetry.Telemetry{Context: &modeltelemetry.ContextUsage{UsedTokens: &used}}, want: false},
		{name: "rate limits observed", telemetry: modeltelemetry.Telemetry{RateLimits: []modeltelemetry.RateLimitWindow{{ID: "5h"}}}, want: false},
		{name: "cost observed", telemetry: modeltelemetry.Telemetry{Cost: &modeltelemetry.SessionCost{}}, want: false},
		{name: "model observed", telemetry: modeltelemetry.Telemetry{Model: &modeltelemetry.Identity{ID: "m"}}, want: false},
	}
	for _, tc := range cases {
		if got := tc.telemetry.Empty(); got != tc.want {
			t.Fatalf("%s: Empty() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
