package double_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
)

func TestClockAdvance(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		advances []time.Duration
		want     time.Time
	}{
		{name: "untouched", want: start},
		{name: "one step", advances: []time.Duration{time.Minute}, want: start.Add(time.Minute)},
		{name: "steps add up", advances: []time.Duration{time.Minute, time.Hour}, want: start.Add(time.Hour + time.Minute)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clock := double.NewClock(start)
			for _, elapsed := range tc.advances {
				clock.Advance(elapsed)
			}
			if got := clock.Now(); !got.Equal(tc.want) {
				t.Fatalf("Now = %v, want %v", got, tc.want)
			}
		})
	}
}
