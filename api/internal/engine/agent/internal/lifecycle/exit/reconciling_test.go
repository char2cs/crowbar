package exit_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/abandonfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/reconcilefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/sessionfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
)

type exitReconcileCase struct {
	name       string
	registered bool
	started    bool
	Cause      string
	exit       runlive.RunnerExit
	wantReason string
	wantRows   bool
	wantRetire []string
}

type exitRig struct {
	reconcile exit.Reconcile
	Live      table.Table[runlive.RunnerExit]
	Store     *preparefix.FakeLedger
	retirer   *sessionfix.FakeRetirer
	answers   *fakeReleases
	Injection *abandonfix.FakeInjections
}

func newExitRig(
	t *testing.T,
) exitRig {
	t.Helper()
	store := preparefix.NewFakeLedger()
	live := resumefix.LiveWith(t, nil)
	retirer := &sessionfix.FakeRetirer{}
	answers := &fakeReleases{}
	injections := &abandonfix.FakeInjections{}
	forget := exit.NewForget(injections, presence.NewSurfaces(), answers)
	losses := resume.NewLosses(store, live, connfix.NewConns())
	reconcile := exit.NewReconcile(forget, live, store, losses, retirer, resumefix.FakeSnapshots{})
	return exitRig{
		reconcile: reconcile, Live: live, Store: store, retirer: retirer, answers: answers, Injection: injections,
	}
}

func (c exitReconcileCase) run(
	t *testing.T,
) {
	t.Helper()
	rig := newExitRig(t)
	ctx := context.Background()
	if c.registered {
		require.NoError(t, rig.Live.Add(model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "claude"}))
		rig.Live.NoteExit("r1", c.exit)
		rig.Live.NoteCause("r1", c.Cause)
	}
	if c.started {
		rig.Live.MarkStarted("r1")
		_, _, err := rig.Store.Append(ctx, "t1", reconcilefix.StartedRow(t, "r1"))
		require.NoError(t, err)
	}
	require.Equal(t, c.wantReason, rig.reconcile.Reconcile(ctx, "r1"))
	require.Equal(t, []string{"r1"}, rig.answers.released)
	require.Equal(t, []string{"r1"}, rig.Injection.Forgot)
	require.Equal(t, c.wantRetire, rig.retirer.Retired)
	_, live := rig.Live.ByRunner("r1")
	require.False(t, live)
	st, err := rig.Store.State(ctx, "t1")
	require.NoError(t, err)
	_, running := st.LiveRunner()
	require.False(t, running)
	exit, recorded := st.LastExit()
	require.Equal(t, c.wantRows, recorded)
	if c.wantRows {
		require.Equal(t, runner.ExitRecord{RunnerID: "r1", Reason: c.wantReason, ExitCode: c.exit.Code, At: exit.At}, exit)
	}
}

func TestExitReconcileReconcile(t *testing.T) {
	tests := []exitReconcileCase{
		{name: "an unknown runner reconciles to nothing"},
		{name: "a runner that never started leaves no row", registered: true},
		{
			name: "a started runner is recorded as exited", registered: true, started: true,
			exit: runlive.RunnerExit{Code: 3}, wantReason: model.AgentExitExited, wantRows: true, wantRetire: []string{"t1/r1"},
		},
		{
			name: "a noted cause names the exit", registered: true, started: true, Cause: model.AgentExitStopped,
			wantReason: model.AgentExitStopped, wantRows: true, wantRetire: []string{"t1/r1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestExitReconcileReconcileClosesTheHeldAskOfTheKilledRunner(t *testing.T) {
	rig := newExitRig(t)
	ctx := context.Background()
	require.NoError(t, rig.Live.Add(model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "claude"}))
	rig.Live.NoteExit("r1", runlive.RunnerExit{Code: 137})
	rig.Live.MarkStarted("r1")
	turn, err := ledger.NewRow(ledger.KindTurnStarted, "T1", "", session.TurnStarted{RunnerID: "r1"})
	require.NoError(t, err)
	held, err := ledger.NewRow(ledger.KindAsk, "T1", "", session.Ask{AskID: "a1", Event: "permission", Answerable: true})
	require.NoError(t, err)
	_, _, err = rig.Store.Append(ctx, "t1", reconcilefix.StartedRow(t, "r1"), turn, held)
	require.NoError(t, err)

	rig.reconcile.Reconcile(ctx, "r1")

	for _, row := range rig.Store.Rows {
		if row.Kind != ledger.KindAskResolved {
			continue
		}
		body, err := ledger.DecodeBody[session.AskResolved](row)
		require.NoError(t, err)
		require.Equal(t, session.AskResolved{AskID: "a1", Resolution: prompt.ResolutionProceeded}, body)
		return
	}
	require.FailNow(t, "the held ask of the killed runner was never resolved")
}
