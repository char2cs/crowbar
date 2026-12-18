package containment_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func crashAt(
	t *testing.T,
	c *containment.Containment,
	clock *fakeClock,
	start time.Time,
	offsets []time.Duration,
) {
	t.Helper()
	for _, offset := range offsets {
		clock.set(start.Add(offset))
		require.Error(t, run(c, git, trap))
	}
}

func TestCrashRecordStateTransitions(t *testing.T) {
	tests := []struct {
		name   string
		crash  []time.Duration
		at     time.Duration
		expect containment.CrashState
	}{
		{name: "fresh", at: 0, expect: containment.CrashStateHealthy},
		{
			name:   "inside backoff",
			crash:  []time.Duration{0},
			at:     time.Second - 1,
			expect: containment.CrashStateBackoff,
		},
		{
			name:   "after backoff",
			crash:  []time.Duration{0},
			at:     time.Second,
			expect: containment.CrashStateHealthy,
		},
		{
			name:   "limit inside window",
			crash:  []time.Duration{0, time.Minute, 2 * time.Minute},
			at:     10 * time.Minute,
			expect: containment.CrashStateCrashed,
		},
		{
			name:   "old crash expires",
			crash:  []time.Duration{0, time.Minute, ceiling.CrashWindow},
			at:     ceiling.CrashWindow + time.Hour,
			expect: containment.CrashStateHealthy,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, clock := newFixture()
			start := clock.Now()
			crashAt(t, c, clock, start, tt.crash)
			clock.set(start.Add(tt.at))

			require.Equal(t, tt.expect, c.Status(git).State)
		})
	}
}

func TestCrashRecordRestartClearsHistory(t *testing.T) {
	c, _ := newFixture()
	for range ceiling.CrashLimit {
		require.Error(t, run(c, git, trap))
		c.Restart(git)
	}

	require.Equal(t, containment.CrashStateHealthy, c.Status(git).State)
	require.Error(t, run(c, git, trap))
	require.Equal(t, containment.CrashStateBackoff, c.Status(git).State)
}
