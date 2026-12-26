package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
)

func startAll(
	t *testing.T,
	queue *testkit.QueuedStart,
	times int,
) (
	pids []int,
	errs []error,
) {
	t.Helper()
	for range times {
		started, err := queue.Start(t.Context(), engine.Spec{})
		errs = append(errs, err)
		if err == nil {
			pids = append(pids, started.PID())
		}
	}
	return pids, errs
}

func TestQueuedStart(t *testing.T) {
	first, second := &testkit.FakeEngine{Pid: 1}, &testkit.FakeEngine{Pid: 2}
	tests := []struct {
		name       string
		queue      *testkit.QueuedStart
		times      int
		wantPIDs   []int
		wantErr    error
		wantStarts int
	}{
		{name: "engines in order", queue: &testkit.QueuedStart{Engines: []*testkit.FakeEngine{first, second}}, times: 2, wantPIDs: []int{1, 2}, wantStarts: 2},
		{name: "start failure", queue: &testkit.QueuedStart{Err: testkit.ErrBoom}, times: 1, wantErr: testkit.ErrBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pids, errs := startAll(t, tc.queue, tc.times)
			require.ErrorIs(t, errs[0], tc.wantErr)
			require.Equal(t, tc.wantPIDs, pids)
			require.Equal(t, tc.wantStarts, tc.queue.Starts)
		})
	}
}
