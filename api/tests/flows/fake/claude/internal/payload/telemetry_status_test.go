package payload

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"
)

func TestStatusFields(t *testing.T) {
	tests := []struct {
		name   string
		action progress.Telemetry
		want   Payload
	}{
		{name: "empty", action: progress.Telemetry{}, want: Payload{"context_window": Payload{}, "cost": Payload{}}},
		{
			name:   "input tokens fill the gap",
			action: progress.Telemetry{InputTokens: 10, OutputTokens: 2},
			want:   Payload{"context_window": Payload{"total_input_tokens": 10, "total_output_tokens": 2}, "cost": Payload{}},
		},
		{
			name:   "used tokens win over input tokens",
			action: progress.Telemetry{InputTokens: 10, Context: map[string]any{"used_tokens": 7}},
			want:   Payload{"context_window": Payload{"total_input_tokens": 7}, "cost": Payload{}},
		},
		{
			name:   "unknown keys are dropped",
			action: progress.Telemetry{Cost: map[string]any{"total_usd": 1, "bogus": 2}},
			want:   Payload{"context_window": Payload{}, "cost": Payload{"total_cost_usd": 1}},
		},
		{
			name:   "model and windows",
			action: progress.Telemetry{Model: map[string]any{"id": "m"}, RateLimits: map[string]any{"seven_day": map[string]any{"used_percent": 12}, "odd": 1}},
			want: Payload{
				"context_window": Payload{}, "cost": Payload{}, "model": Payload{"id": "m"},
				"rate_limits": Payload{"seven_day": Payload{"used_percentage": 12}, "odd": Payload{}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, StatusFields(tc.action))
		})
	}
}
