package due_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/unviewedfix"
)

type fakeDueExecutor struct {
	executed chan string
	Err      error
}

func (e fakeDueExecutor) Execute(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	e.executed <- threadID
	return true, e.Err
}

type fakeDueWaiting struct {
	ids []string
	Err error
}

func (w fakeDueWaiting) Threads(
	_ context.Context,
) (
	[]string,
	error,
) {
	return w.ids, w.Err
}

type dueChangedCase struct {
	name string
	Rows []ledger.Row
	want bool
	Err  error
}

func (c dueChangedCase) run(
	t *testing.T,
) {
	t.Helper()
	st, err := haltfix.StoreWith(t, c.Rows).State(context.Background(), "t1")
	require.NoError(t, err)
	executor := fakeDueExecutor{executed: make(chan string, 2), Err: c.Err}
	background := presence.NewBackground()
	due.NewWatch(executor, fakeDueWaiting{}, background).Changed("t1", st)
	if c.want {
		require.Equal(t, "t1", <-executor.executed)
	}
	background.Stop()
	require.Empty(t, executor.executed)
}

func TestDueWatchChanged(t *testing.T) {
	requested := unviewedfix.MoveRow(t, runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"})
	tests := []dueChangedCase{
		{name: "a quiet thread with a move is executed", Rows: []ledger.Row{requested}, want: true},
		{name: "a failing move is logged and not fatal", Rows: []ledger.Row{requested}, want: true, Err: errors.New("boom")},
		{name: "a move already applying is left to boot reconcile", Rows: []ledger.Row{unviewedfix.MoveRow(t, runner.Move{Phase: runner.MoveApplying, RequestID: "m1", To: "f1"})}},
		{name: "a thread without a move is ignored"},
		{name: "a busy thread keeps its move queued", Rows: append(haltfix.RunningTurnRows(t, "r1"), requested)},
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
	background := presence.NewBackground()
	err := due.NewWatch(executor, c.waiting, background).Resume(context.Background())
	capabilityfix.RequireFailure(t, err, c.wantErr)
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
		{name: "a failed listing is reported", waiting: fakeDueWaiting{Err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
