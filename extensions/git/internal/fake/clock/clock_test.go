package clock_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
)

func TestClock(t *testing.T) {
	start := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name      string
		act       func(clock *clock.Clock)
		wantNow   time.Time
		wantSlept []time.Duration
	}{
		{
			name:    "advance moves time without recording a sleep",
			act:     func(timeSource *clock.Clock) { timeSource.Advance(time.Minute) },
			wantNow: start.Add(time.Minute),
		},
		{
			name: "sleep moves time instantly and records the pause",
			act: func(timeSource *clock.Clock) {
				timeSource.Sleep(150 * time.Millisecond)
				timeSource.Sleep(150 * time.Millisecond)
			},
			wantNow:   start.Add(300 * time.Millisecond),
			wantSlept: []time.Duration{150 * time.Millisecond, 150 * time.Millisecond},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			timeSource := clock.New(start)
			tc.act(timeSource)
			expect.Equal(t, timeSource.Now(), tc.wantNow)
			expect.Equal(t, timeSource.Slept(), tc.wantSlept)
		})
	}
}
