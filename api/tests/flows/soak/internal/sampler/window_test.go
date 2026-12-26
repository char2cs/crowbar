package sampler_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
)

func TestPlanWindow(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		warmup   time.Duration
		interval time.Duration
	}{
		{name: "smoke run halves", duration: 20 * time.Second, warmup: 10 * time.Second, interval: time.Second},
		{name: "just under the threshold", duration: 119 * time.Minute, warmup: 119 * time.Minute / 2, interval: 29750 * time.Millisecond},
		{name: "nightly", duration: 8 * time.Hour, warmup: time.Hour, interval: time.Minute},
		{name: "weekly", duration: 72 * time.Hour, warmup: time.Hour, interval: time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			window := sampler.PlanWindow(tt.duration)

			assert.Equal(t, tt.warmup, window.Warmup)
			assert.Equal(t, tt.duration, window.Duration)
			assert.Equal(t, tt.interval, window.Interval())
		})
	}
}
