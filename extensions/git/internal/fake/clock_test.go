package fake_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestClock(t *testing.T) {
	start := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name      string
		act       func(clock *fake.Clock)
		wantNow   time.Time
		wantSlept []time.Duration
	}{
		{
			name:    "advance moves time without recording a sleep",
			act:     func(clock *fake.Clock) { clock.Advance(time.Minute) },
			wantNow: start.Add(time.Minute),
		},
		{
			name: "sleep moves time instantly and records the pause",
			act: func(clock *fake.Clock) {
				clock.Sleep(150 * time.Millisecond)
				clock.Sleep(150 * time.Millisecond)
			},
			wantNow:   start.Add(300 * time.Millisecond),
			wantSlept: []time.Duration{150 * time.Millisecond, 150 * time.Millisecond},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clock := fake.NewClock(start)
			tc.act(clock)
			requireEqual(t, clock.Now(), tc.wantNow)
			requireEqual(t, clock.Slept(), tc.wantSlept)
		})
	}
}
