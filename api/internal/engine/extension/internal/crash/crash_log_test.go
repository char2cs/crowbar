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
		record.Crash(epoch(), "trap")
	}

	require.Equal(t, tt.want, record.State(epoch().Add(tt.advance)))
}

func TestRecord_RestartClearsTheCrashes(t *testing.T) {
	record := crash.NewRecord()
	for range ceiling.CrashLimit {
		record.Crash(epoch(), "trap")
	}

	record.Restart(epoch())

	require.Equal(t, crash.StateHealthy, record.State(epoch()))
	require.Equal(t, uint64(ceiling.CrashLimit), record.Status(epoch()).Counters.Crashes)
}

func TestRecord_CountersAccumulate(t *testing.T) {
	record := crash.NewRecord()

	record.Called()
	record.Called()
	record.TimedOut()
	record.Limited(crash.LimitCPU)

	require.Equal(t, crash.Counters{Calls: 2, Timeouts: 1, LastLimit: crash.LimitCPU}, record.Status(epoch()).Counters)
}

func TestRecord_SucceededReportsTheRecoveryOnce(t *testing.T) {
	tests := []recoveryCase{
		{name: "never crashed"},
		{name: "still backing off", crashes: 1},
		{name: "backoff passed", crashes: 1, advance: ceiling.CrashBackoffFirst, want: true},
		{name: "crashed", crashes: ceiling.CrashLimit, advance: ceiling.CrashBackoffSecond},
		{name: "restarted", crashes: 1, advance: ceiling.CrashBackoffFirst, restart: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type recoveryCase struct {
	name    string
	crashes int
	advance time.Duration
	restart bool
	want    bool
}

func (c recoveryCase) check(t *testing.T) {
	record := crashedRecord(c.crashes)
	if c.restart {
		record.Restart(epoch())
	}
	now := epoch().Add(c.advance)

	require.Equal(t, c.want, record.Succeeded(now))
	require.False(t, record.Succeeded(now))
}

func crashedRecord(
	crashes int,
) (
	record crash.Record,
) {
	record = crash.NewRecord()
	for range crashes {
		record.Crash(epoch(), "trap")
	}
	return record
}
