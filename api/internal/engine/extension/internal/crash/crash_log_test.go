package crash_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const (
	refresh = "refresh"
	prune   = "prune"
	reason  = "trapped"
)

func failStarts(
	record crash.Record,
	times int,
) (
	crashed bool,
) {
	for range times {
		crashed = record.StartFailed(reason)
	}
	return crashed
}

func failJob(
	record crash.Record,
	times int,
) (
	stopped bool,
) {
	for range times {
		stopped = record.JobFailed(refresh, reason)
	}
	return stopped
}

func TestRecord_OnlyFailingToStartInARowIsACrashedExtension(t *testing.T) {
	record := crash.NewRecord()

	require.False(t, failStarts(record, ceiling.FailuresInARow-1))
	record.Started()
	require.False(t, failStarts(record, ceiling.FailuresInARow-1))
	require.Equal(t, crash.StateHealthy, record.Status().State)

	require.True(t, record.StartFailed(reason))

	require.Equal(t, crash.StateCrashed, record.Status().State)
	require.Equal(t, reason, record.Status().Reason)
}

func TestRecord_CrashesAloneNeverCrashTheExtension(t *testing.T) {
	record := crash.NewRecord()

	for range ceiling.FailuresInARow * 10 {
		record.Crashed()
	}

	require.Equal(t, crash.StateHealthy, record.Status().State)
	require.Equal(t, uint64(ceiling.FailuresInARow*10), record.Status().Counters.Crashes)
}

func TestRecord_AJobThatFailsInARowStopsAlone(t *testing.T) {
	record := crash.NewRecord()

	require.False(t, failJob(record, ceiling.FailuresInARow-1))
	record.JobDone(refresh)
	require.False(t, failJob(record, ceiling.FailuresInARow-1))
	require.False(t, record.Stopped(refresh))

	require.True(t, record.JobFailed(refresh, reason))

	require.True(t, record.Stopped(refresh))
	require.False(t, record.Stopped(prune))
	require.Equal(t, crash.StateHealthy, record.Status().State)
	require.Equal(t, map[string]string{refresh: reason}, record.Status().Stopped)
}

func TestRecord_AStoppedJobIsToldOnce(t *testing.T) {
	record := crash.NewRecord()

	require.True(t, failJob(record, ceiling.FailuresInARow))

	require.False(t, record.JobFailed(refresh, reason))
}

func TestRecord_ALateSuccessOfAStoppedJobStartsItAgain(t *testing.T) {
	record := crash.NewRecord()
	failJob(record, ceiling.FailuresInARow)

	record.JobDone(refresh)

	require.False(t, record.Stopped(refresh))
	require.Empty(t, record.Status().Stopped)
}

func TestRecord_RestartForgetsTheFailuresAndKeepsTheCounters(t *testing.T) {
	record := crash.NewRecord()
	record.Crashed()
	failStarts(record, ceiling.FailuresInARow)
	failJob(record, ceiling.FailuresInARow)

	record.Restart()

	require.Equal(t, crash.Status{State: crash.StateHealthy, Stopped: map[string]string{}, Counters: crash.Counters{Crashes: 1}}, record.Status())
	require.False(t, record.Stopped(refresh))
}

func TestRecord_CountersAccumulate(t *testing.T) {
	record := crash.NewRecord()

	record.Called()
	record.Called()
	record.TimedOut()
	record.Denied()
	record.Limited(crash.LimitCPU)

	require.Equal(t, crash.Counters{Calls: 2, Timeouts: 1, DeniedGrants: 1, LastLimit: crash.LimitCPU}, record.Status().Counters)
}
