package lifecycle_test

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	modelexit "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	threadattached "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
	threadbackground "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	threadrunning "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/running"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

const (
	nativeThread  = "t1"
	nativeRunner  = "r1"
	nativeSession = "S1"
	nativeView    = "view-1"
)

type nativeTerminal struct {
	mu        sync.Mutex
	created   [][]string
	terminate []string
	exits     []func(int, string)
	createErr error
}

func (n *nativeTerminal) CreateCommand(
	_ context.Context,
	_ string,
	_ string,
	argv []string,
	_ []string,
	onExit func(int, string),
) (
	string,
	error,
) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.createErr != nil {
		return "", n.createErr
	}
	n.created = append(n.created, argv)
	n.exits = append(n.exits, onExit)
	return nativeView, nil
}

func (n *nativeTerminal) TerminateGraceful(
	_ context.Context,
	sessionID string,
) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.terminate = append(n.terminate, sessionID)
	return nil
}

func (n *nativeTerminal) Write(
	_ context.Context,
	_ string,
	_ []byte,
) error {
	return nil
}

func (n *nativeTerminal) exit() {
	n.mu.Lock()
	onExit := n.exits[len(n.exits)-1]
	n.mu.Unlock()
	onExit(0, "")
}

type identityBin struct{}

func (identityBin) Resolve(
	name string,
) string {
	return name
}

type nativeExits struct {
	*fakeExits
	done chan struct{}
}

func (e *nativeExits) Reconcile(
	ctx context.Context,
	runnerID string,
) string {
	reason := e.fakeExits.Reconcile(ctx, runnerID)
	e.done <- struct{}{}
	return reason
}

type nativeTransport struct {
	mu          sync.Mutex
	argv        []string
	reconnected []string
	done        chan struct{}
}

func (n *nativeTransport) AttachArgv(
	_ *spawn.AliasDescriptor,
	tctx template.Ctx,
) []string {
	if n.argv == nil {
		return nil
	}
	return append(append([]string{}, n.argv...), tctx.Session)
}

func (n *nativeTransport) ForSurface(
	_ context.Context,
	runnerID string,
	_ *spawn.AliasDescriptor,
	_ template.Ctx,
	_ string,
	_ string,
) (
	[]string,
	error,
) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.reconnected = append(n.reconnected, runnerID)
	n.done <- struct{}{}
	return nil, nil
}

type nativeWorld struct {
	live       *lifecycle.RunnerLive
	conns      *lifecycle.RunnerConns
	attached   *threadattached.Attached[*spawn.AliasDescriptor]
	surfaces   *surface.Surfaces
	running    *threadrunning.Running
	background *threadbackground.Background
	terminal   *nativeTerminal
	transport  *nativeTransport
	exits      *nativeExits
	done       chan struct{}
	ledger     *fakeLedger
	attach     *lifecycle.NativeAttach
	detach     *lifecycle.NativeDetach
	view       *lifecycle.NativeView
	conn       *lifecycle.RunnerConn
}

func newNativeWorld(
	t *testing.T,
	attachArgv []string,
) (
	w *nativeWorld,
) {
	t.Helper()
	w = newUnturnedNativeWorld(t, attachArgv)
	w.seedTurn(t)
	return w
}

func newUnturnedNativeWorld(
	t *testing.T,
	attachArgv []string,
) (
	w *nativeWorld,
) {
	t.Helper()
	done := make(chan struct{}, 4)
	w = &nativeWorld{
		done:       done,
		live:       table.NewTable[lifecycle.RunnerExit](),
		conns:      newConns(),
		attached:   threadattached.NewAttached[*spawn.AliasDescriptor](),
		surfaces:   surface.NewSurfaces(),
		running:    threadrunning.NewRunning(),
		background: threadbackground.NewBackground(),
		terminal:   &nativeTerminal{},
		transport:  &nativeTransport{argv: attachArgv, done: done},
		exits:      &nativeExits{fakeExits: &fakeExits{}, done: done},
		ledger:     newFakeLedger(),
	}
	t.Cleanup(w.background.Stop)
	w.seedSession(t)
	w.conn = newConn(t)
	w.conn.Bind(shippedDescriptor(t, "codex"), template.Ctx{Cwd: "/w"})
	require.NoError(t, w.live.Add(session.Runner{ID: nativeRunner, ProviderID: "codex", CurrentChatID: nativeThread}))
	w.live.MarkStarted(nativeRunner)
	w.conns.Set(nativeRunner, w.conn)
	w.compose()
	return w
}

func (w *nativeWorld) seedSession(
	t *testing.T,
) {
	t.Helper()
	bound, err := ledger.NewRow(ledger.KindSessionBound, "", "", ledger.SessionBound{
		Provider: "codex", SessionID: nativeSession, Cause: ledger.CauseAssigned,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), nativeThread, bound)
	require.NoError(t, err)
}

func (w *nativeWorld) seedTurn(
	t *testing.T,
) {
	t.Helper()
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", ledger.TurnStarted{Provider: "codex", SessionID: nativeSession})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), nativeThread, started)
	require.NoError(t, err)
}

func (w *nativeWorld) compose() {
	holds := hold.NewHolds(hold.NewLocks(), hold.NewParks())
	handover := lifecycle.NewProcessHandover(w.conns, w.attached, w.live, w.exits)
	records := &fakeRecords{records: map[string]record.Record{nativeThread: {ID: nativeThread, SpaceID: "s1"}}}
	w.attach = lifecycle.NewNativeAttach(
		w.conns, w.attached, w.surfaces, w.running, w.terminal, identityBin{}, w.ledger, records, w.transport, handover,
		fakeSnapshots{},
	)
	w.detach = lifecycle.NewNativeDetach(
		w.live, w.attached, w.surfaces, w.running, phase.NewPhases(fakeSnapshots{}), w.terminal, w.transport,
		lifecycle.NewApiserveWatch(w.conns), handover, w.exits,
	)
	w.view = lifecycle.NewNativeView(holds, w.live, w.attached, w.background, handover, w.attach, w.detach)
}

func TestNativeViewShowHandsTheAPIProcessOver(t *testing.T) {
	w := newNativeWorld(t, []string{"codex", "resume"})

	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.Len(t, w.terminal.created, 1)
	require.Equal(t, []string{"codex", "resume", nativeSession}, w.terminal.created[0])
	require.True(t, w.conn.Detached())
	_, connected := w.conns.Get(nativeRunner)
	require.False(t, connected)
	view, showing := w.attached.Get(nativeRunner)
	require.True(t, showing)
	require.Equal(t, nativeView, view.TerminalSessionID)
	require.Equal(t, nativeSession, view.Template.Session)
	require.Equal(t, session.SurfaceTerminal, w.surfaces.Get(nativeRunner))
	require.Empty(t, w.exits.reconciled)
}

func TestNativeViewShowIsIdempotentWhileShowing(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.Len(t, w.terminal.created, 1)
}

func TestNativeViewShowWithoutASettledRunnerDoesNothing(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})

	require.NoError(t, w.view.Show(t.Context(), "other"))

	require.Empty(t, w.terminal.created)
}

func TestNativeViewHideReturnsTheProcessToTheAPI(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.NoError(t, w.view.Hide(t.Context(), nativeThread))

	require.Equal(t, []string{nativeView}, w.terminal.terminate)
	require.Equal(t, []string{nativeRunner}, w.transport.reconnected)
	_, showing := w.attached.Get(nativeRunner)
	require.False(t, showing)
	require.Equal(t, session.SurfaceChat, w.surfaces.Get(nativeRunner))
}

func TestNativeViewHideWithoutANativeViewDoesNothing(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})

	require.NoError(t, w.view.Hide(t.Context(), nativeThread))

	require.Empty(t, w.terminal.terminate)
	require.Empty(t, w.transport.reconnected)
}

func TestNativeViewReturnsToTheAPIWhenTheNativeViewExits(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	w.terminal.exit()
	<-w.done

	require.Equal(t, []string{nativeRunner}, w.transport.reconnected)
	_, showing := w.attached.Get(nativeRunner)
	require.False(t, showing)
}

func TestNativeViewEndsAnEndingRunnerWhenItsNativeViewExits(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))
	w.attached.Drop(nativeRunner)
	_, marked := w.live.MarkExiting(nativeRunner, modelexit.Displaced)
	require.True(t, marked)

	w.terminal.exit()
	<-w.done

	require.Equal(t, []string{nativeRunner}, w.exits.reconciled)
}
