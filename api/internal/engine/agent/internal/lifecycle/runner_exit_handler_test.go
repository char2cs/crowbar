package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type fakeLocker struct {
	locked   []string
	unlocked int
	err      error
}

func (l *fakeLocker) Lock(
	_ context.Context,
	chatID string,
) (
	func(),
	error,
) {
	l.locked = append(l.locked, chatID)
	return func() { l.unlocked++ }, l.err
}

type exitHandlerCase struct {
	name         string
	started      bool
	lockErr      error
	wantReaped   []string
	wantLocked   []string
	wantEnded    bool
	wantRecorded bool
}

func (c exitHandlerCase) run(
	t *testing.T,
) {
	t.Helper()
	rig := newExitRig(t)
	ctx := context.Background()
	require.NoError(t, rig.live.Add(session.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "claude"}))
	if c.started {
		rig.live.MarkStarted("r1")
		_, _, err := rig.store.Append(ctx, "t1", startedRow(t, "r1"))
		require.NoError(t, err)
	}
	dirs := &fakeDirs{}
	locks := &fakeLocker{err: c.lockErr}
	handler := lifecycle.NewRunnerExitHandler(rig.reconcile, rig.live, locks, dirs, newConns())
	handler.OnExit("home", "r1", "tmp", lifecycle.ResumeWatch{})(7, "screen")
	require.Equal(t, c.wantReaped, dirs.reaped)
	require.Equal(t, c.wantLocked, locks.locked)
	_, live := rig.live.ByRunner("r1")
	require.Equal(t, !c.wantEnded, live)
	st, err := rig.store.State(ctx, "t1")
	require.NoError(t, err)
	exit, recorded := st.LastExit()
	require.Equal(t, c.wantRecorded, recorded)
	if recorded {
		require.Equal(t, 7, exit.ExitCode)
	}
}

func TestRunnerExitHandlerOnExit(t *testing.T) {
	tests := []exitHandlerCase{
		{name: "an exit before the launch is recorded waits for it", wantReaped: []string{"tmp"}},
		{
			name: "a started runner is ended under the thread lock", started: true, wantReaped: []string{"tmp"},
			wantLocked: []string{"t1"}, wantEnded: true, wantRecorded: true,
		},
		{
			name: "a thread that cannot be locked keeps the runner", started: true, lockErr: errors.New("busy"),
			wantReaped: []string{"tmp"}, wantLocked: []string{"t1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestRunnerExitHandlerEndUnheld(t *testing.T) {
	rig := newExitRig(t)
	locks := &fakeLocker{}
	handler := lifecycle.NewRunnerExitHandler(rig.reconcile, rig.live, locks, &fakeDirs{}, newConns())
	handler.EndUnheld(context.Background(), "gone")
	require.Empty(t, locks.locked)
	require.Equal(t, []string{"gone"}, rig.answers.released)
	require.Empty(t, handler.Reconcile(context.Background(), "gone"))
}
