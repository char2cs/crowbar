package crash_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func epoch() time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}

type testRecord_StateFollowsTheCrashesCase struct {
	name    string
	crashes int
	advance time.Duration
	want    crash.State
}

func TestRecord_StateFollowsTheCrashes(t *testing.T) {
	tests := []testRecord_StateFollowsTheCrashesCase{
		{name: "never crashed", want: crash.StateHealthy},
		{name: "backing off after a crash", crashes: 1, want: crash.StateBackoff},
		{name: "healthy once the backoff passed", crashes: 1, advance: ceiling.CrashBackoffFirst, want: crash.StateHealthy},
		{name: "crashed at the limit", crashes: ceiling.CrashLimit, want: crash.StateCrashed},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testRecord_StateFollowsTheCrashesCase) run(
	t *testing.T,
) {
	record := crash.NewRecord()
	for range tt.crashes {
		record.Failing.Crash(epoch())
	}

	require.Equal(t, tt.want, record.Reading.State(epoch().Add(tt.advance)))
}

func TestRecord_RestartClearsTheCrashes(t *testing.T) {
	record := crash.NewRecord()
	for range ceiling.CrashLimit {
		record.Failing.Crash(epoch())
	}

	record.Failing.Restart(epoch())

	require.Equal(t, crash.StateHealthy, record.Reading.State(epoch()))
	require.Equal(t, uint64(ceiling.CrashLimit), record.Reading.Status(epoch()).Counters.Crashes)
}

func TestRecord_CountersAccumulate(t *testing.T) {
	record := crash.NewRecord()

	record.Counting.Called()
	record.Counting.Called()
	record.Counting.TimedOut()
	record.Counting.Limited(crash.LimitCPU)

	require.Equal(t, crash.Counters{Calls: 2, Timeouts: 1, LastLimit: crash.LimitCPU}, record.Reading.Status(epoch()).Counters)
}
