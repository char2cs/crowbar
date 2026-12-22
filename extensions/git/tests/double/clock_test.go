package double_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/tests/double"
)

type clockAdvanceCase struct {
	name     string
	advances []time.Duration
	want     time.Time
}

func TestClockAdvance(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	tests := []clockAdvanceCase{
		{name: "untouched", want: start},
		{name: "one step", advances: []time.Duration{time.Minute}, want: start.Add(time.Minute)},
		{name: "steps add up", advances: []time.Duration{time.Minute, time.Hour}, want: start.Add(time.Hour + time.Minute)},
	}
	verify := func(
		t *testing.T,
		tc clockAdvanceCase,
	) {
		t.Helper()
		clock := double.NewClock(start)
		for _, elapsed := range tc.advances {
			clock.Advance(elapsed)
		}
		if got := clock.Now(); !got.Equal(tc.want) {
			t.Fatalf("Now = %v, want %v", got, tc.want)
		}
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}
