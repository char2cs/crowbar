package model_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestTelemetry_Empty(t *testing.T) {
	used := 10
	cases := []struct {
		name      string
		telemetry model.Telemetry
		want      bool
	}{
		{name: "nothing observed", telemetry: model.Telemetry{}, want: true},
		{name: "context observed", telemetry: model.Telemetry{Context: &model.ContextUsage{UsedTokens: &used}}, want: false},
		{name: "rate limits observed", telemetry: model.Telemetry{RateLimits: []model.RateLimitWindow{{ID: "5h"}}}, want: false},
		{name: "cost observed", telemetry: model.Telemetry{Cost: &model.SessionCost{}}, want: false},
		{name: "model observed", telemetry: model.Telemetry{Model: &model.Identity{ID: "m"}}, want: false},
	}
	for _, tc := range cases {
		if got := tc.telemetry.Empty(); got != tc.want {
			t.Fatalf("%s: Empty() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
