package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	threadbackground "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
)

type fakeDueExecutor struct {
	executed chan string
	err      error
}

func (e fakeDueExecutor) Execute(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	e.executed <- threadID
	return true, e.err
}

type fakeDueWaiting struct {
	ids []string
	err error
}

func (w fakeDueWaiting) Threads(
	_ context.Context,
) (
	[]string,
	error,
) {
	return w.ids, w.err
}

type dueChangedCase struct {
	name string
	rows []ledger.Row
	want bool
	err  error
}

func (c dueChangedCase) run(
	t *testing.T,
) {
	t.Helper()
	st, err := storeWith(t, c.rows).State(context.Background(), "t1")
	require.NoError(t, err)
	executor := fakeDueExecutor{executed: make(chan string, 2), err: c.err}
	background := threadbackground.NewBackground()
	lifecycle.NewDueWatch(executor, fakeDueWaiting{}, background).Changed("t1", st)
	if c.want {
		require.Equal(t, "t1", <-executor.executed)
	}
	background.Stop()
	require.Empty(t, executor.executed)
}

func TestDueWatchChanged(t *testing.T) {
	requested := moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "f1"})
	tests := []dueChangedCase{
		{name: "a quiet thread with a move is executed", rows: []ledger.Row{requested}, want: true},
		{name: "a failing move is logged and not fatal", rows: []ledger.Row{requested}, want: true, err: errors.New("boom")},
		{name: "a move already applying is left to boot reconcile", rows: []ledger.Row{moveRow(t, ledger.Move{Phase: ledger.MoveApplying, RequestID: "m1", To: "f1"})}},
		{name: "a thread without a move is ignored"},
		{name: "a busy thread keeps its move queued", rows: append(runningTurnRows(t, "r1"), requested)},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type dueResumeCase struct {
	name    string
	waiting fakeDueWaiting
	want    []string
	wantErr string
}

func (c dueResumeCase) run(
	t *testing.T,
) {
	t.Helper()
	executor := fakeDueExecutor{executed: make(chan string, 4)}
	background := threadbackground.NewBackground()
	err := lifecycle.NewDueWatch(executor, c.waiting, background).Resume(context.Background())
	requireFailure(t, err, c.wantErr)
	var got []string
	for range c.want {
		got = append(got, <-executor.executed)
	}
	background.Stop()
	require.ElementsMatch(t, c.want, got)
	require.Empty(t, executor.executed)
}

func TestDueWatchResume(t *testing.T) {
	tests := []dueResumeCase{
		{name: "every waiting thread is executed", waiting: fakeDueWaiting{ids: []string{"t1", "t2"}}, want: []string{"t1", "t2"}},
		{name: "nothing waiting executes nothing"},
		{name: "a failed listing is reported", waiting: fakeDueWaiting{err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
