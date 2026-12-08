package containment

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func crashedAt(
	start time.Time,
	offsets []time.Duration,
) (
	rec crashRecord,
) {
	for _, offset := range offsets {
		rec.crash(start.Add(offset))
	}
	return rec
}

func TestCrashRecordStateTransitions(t *testing.T) {
	start := time.Unix(1_000, 0)
	tests := []struct {
		name   string
		crash  []time.Duration
		at     time.Duration
		expect CrashState
	}{
		{name: "fresh", at: 0, expect: CrashStateHealthy},
		{name: "inside backoff", crash: []time.Duration{0}, at: time.Second - 1, expect: CrashStateBackoff},
		{name: "after backoff", crash: []time.Duration{0}, at: time.Second, expect: CrashStateHealthy},
		{
			name:   "limit inside window",
			crash:  []time.Duration{0, time.Minute, 2 * time.Minute},
			at:     10 * time.Minute,
			expect: CrashStateCrashed,
		},
		{
			name:   "old crash expires",
			crash:  []time.Duration{0, time.Minute, model.CrashWindow},
			at:     model.CrashWindow + time.Hour,
			expect: CrashStateHealthy,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := crashedAt(start, tt.crash)

			require.Equal(t, tt.expect, rec.state(start.Add(tt.at)))
		})
	}
}

func TestCrashRecordRestart(t *testing.T) {
	start := time.Unix(1_000, 0)
	var rec crashRecord
	for range model.CrashLimit {
		rec.crash(start)
	}

	rec.restart(start)

	require.Equal(t, CrashStateHealthy, rec.state(start))
	rec.crash(start)
	require.Equal(t, CrashStateBackoff, rec.state(start))
}
