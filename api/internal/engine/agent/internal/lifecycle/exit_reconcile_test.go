package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type exitReconcileCase struct {
	name       string
	registered bool
	started    bool
	cause      string
	exit       lifecycle.RunnerExit
	wantReason string
	wantRows   bool
	wantRetire []string
}

type exitRig struct {
	reconcile *lifecycle.ExitReconcile
	live      *lifecycle.RunnerLive
	store     *fakeLedger
	retirer   *fakeRetirer
	answers   *fakeReleases
	injection *fakeInjections
}

func newExitRig(
	t *testing.T,
) exitRig {
	t.Helper()
	store := newFakeLedger()
	live := liveWith(t, nil)
	retirer := &fakeRetirer{}
	answers := &fakeReleases{}
	injections := &fakeInjections{}
	forget := lifecycle.NewExitForget(injections, thread.NewLiveSurfaces(), answers)
	losses := lifecycle.NewResumeLosses(store, live, newConns())
	reconcile := lifecycle.NewExitReconcile(forget, live, store, losses, retirer, fakeSnapshots{})
	return exitRig{
		reconcile: reconcile, live: live, store: store, retirer: retirer, answers: answers, injection: injections,
	}
}

func (c exitReconcileCase) run(
	t *testing.T,
) {
	t.Helper()
	rig := newExitRig(t)
	ctx := context.Background()
	if c.registered {
		require.NoError(t, rig.live.Add(model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "claude"}))
		rig.live.NoteExit("r1", c.exit)
		rig.live.NoteCause("r1", c.cause)
	}
	if c.started {
		rig.live.MarkStarted("r1")
		_, _, err := rig.store.Append(ctx, "t1", startedRow(t, "r1"))
		require.NoError(t, err)
	}
	require.Equal(t, c.wantReason, rig.reconcile.Reconcile(ctx, "r1"))
	require.Equal(t, []string{"r1"}, rig.answers.released)
	require.Equal(t, []string{"r1"}, rig.injection.forgot)
	require.Equal(t, c.wantRetire, rig.retirer.retired)
	_, live := rig.live.ByRunner("r1")
	require.False(t, live)
	st, err := rig.store.State(ctx, "t1")
	require.NoError(t, err)
	_, running := st.LiveRunner()
	require.False(t, running)
	exit, recorded := st.LastExit()
	require.Equal(t, c.wantRows, recorded)
	if c.wantRows {
		require.Equal(t, transcript.AliasLedgerRunnerExit{RunnerID: "r1", Reason: c.wantReason, ExitCode: c.exit.Code, At: exit.At}, exit)
	}
}

func TestExitReconcileReconcile(t *testing.T) {
	tests := []exitReconcileCase{
		{name: "an unknown runner reconciles to nothing"},
		{name: "a runner that never started leaves no row", registered: true},
		{
			name: "a started runner is recorded as exited", registered: true, started: true,
			exit: lifecycle.RunnerExit{Code: 3}, wantReason: model.AgentExitExited, wantRows: true, wantRetire: []string{"t1/r1"},
		},
		{
			name: "a noted cause names the exit", registered: true, started: true, cause: model.AgentExitStopped,
			wantReason: model.AgentExitStopped, wantRows: true, wantRetire: []string{"t1/r1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
