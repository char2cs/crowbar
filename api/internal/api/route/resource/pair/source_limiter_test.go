package pair_test

import (
	"testing"
	"time"
)

func TestRedeemLimiterRefusesAfterFiveRedeemsPerMinute(t *testing.T) {
	tests := []struct {
		name  string
		steps []step
	}{
		{
			name: "sixth redeem from one source is refused",
			steps: []step{
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 429},
			},
		},
		{
			name: "budget returns once the window has passed",
			steps: []step{
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 429},
				{remote: "192.0.2.1:1", advance: time.Minute + time.Second, want: 401},
			},
		},
		{
			name: "sources keep separate budgets",
			steps: []step{
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 429},
				{remote: "192.0.2.2:1", want: 401},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runRedeemSteps(t, tt.steps)
		})
	}
}
