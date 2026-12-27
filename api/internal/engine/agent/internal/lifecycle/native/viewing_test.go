package native_test

import (
	"context"
	"sync"
	"testing"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/handover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const (
	nativeThread  = "t1"
	nativeRunner  = "r1"
	nativeSession = "S1"
	nativeView    = "view-1"
)

type nativeTerminal struct {
	mu        sync.Mutex
	Created   [][]string
	Terminate []string
	Exits     []func(int, string)
	CreateErr error
}

func (n *nativeTerminal) CreateCommand(
	_ context.Context,
	_ domainterminal.Owner,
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
	if n.CreateErr != nil {
		return "", n.CreateErr
	}
	n.Created = append(n.Created, argv)
	n.Exits = append(n.Exits, onExit)
	return nativeView, nil
}

func (n *nativeTerminal) TerminateGraceful(
	_ context.Context,
	sessionID string,
) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.Terminate = append(n.Terminate, sessionID)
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
	onExit := n.Exits[len(n.Exits)-1]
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
	*native.FakeExits
	done chan struct{}
}

func (e *nativeExits) Reconcile(
	ctx context.Context,
	runnerID string,
) string {
	reason := e.FakeExits.Reconcile(ctx, runnerID)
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
	tctx template.Values,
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
	_ template.Values,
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
	Live       table.Table[runnerexit.Exit]
	Conns      registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	attached   binding.Attached[*spawn.AliasDescriptor]
	surfaces   presence.Surfaces
	running    presence.Running
	background presence.Background
	Terminal   *nativeTerminal
	transport  *nativeTransport
	Exits      *nativeExits
	done       chan struct{}
	ledger     *native.FakeLedger
	attach     attachment.Attach
	detach     attachment.Detach
	view       native.View
	conn       *link.Conn[protocol.Conn, *spawn.AliasDescriptor]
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
		Live:       table.NewTable[runnerexit.Exit](),
		Conns:      native.NewConns(),
		attached:   binding.NewAttached[*spawn.AliasDescriptor](),
		surfaces:   presence.NewSurfaces(),
		running:    presence.NewRunning(),
		background: presence.NewBackground(),
		Terminal:   &nativeTerminal{},
		transport:  &nativeTransport{argv: attachArgv, done: done},
		Exits:      &nativeExits{FakeExits: &native.FakeExits{}, done: done},
		ledger:     native.NewFakeLedger(),
	}
	t.Cleanup(w.background.Stop)
	w.seedSession(t)
	w.conn = native.NewConn(t)
	w.conn.Agent, w.conn.Template = native.ShippedDescriptor(t, "codex"), template.Values{Cwd: "/w"}
	require.NoError(t, w.Live.Add(model.Runner{ID: nativeRunner, ProviderID: "codex", CurrentChatID: nativeThread}))
	w.Live.MarkStarted(nativeRunner)
	w.Conns.Set(nativeRunner, w.conn)
	w.compose()
	return w
}

func (w *nativeWorld) seedSession(
	t *testing.T,
) {
	t.Helper()
	bound, err := modelledger.NewRow(modelledger.KindSessionBound, "", "", session.Bound{
		Provider: "codex", SessionID: nativeSession, Cause: runner.CauseAssigned,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), nativeThread, bound)
	require.NoError(t, err)
}

func (w *nativeWorld) seedTurn(
	t *testing.T,
) {
	t.Helper()
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{Provider: "codex", SessionID: nativeSession})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), nativeThread, started)
	require.NoError(t, err)
}

func (w *nativeWorld) compose() {
	holds := lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks())
	handing := handover.New(w.Conns, w.attached, w.Live, w.Exits)
	records := &native.FakeRecords{Records: map[string]record.Record{nativeThread: {ID: nativeThread, SpaceID: "s1"}}}
	w.attach = attachment.NewAttach(attachment.AttachDeps{
		Conns:             w.Conns,
		Attached:          w.attached,
		Surfaces:          w.surfaces,
		Running:           w.running,
		Terminal:          w.Terminal,
		Bin:               identityBin{},
		Ledger:            w.ledger,
		GetRecord:         records.Get,
		AttachArgv:        w.transport.AttachArgv,
		HandOver:          handing.HandOver,
		ExitUnlessAnother: handing.ExitUnlessAnother,
		Touch:             native.FakeSnapshots{},
	})
	w.detach = attachment.NewDetach(attachment.DetachDeps{
		Live:              w.Live,
		Attached:          w.attached,
		Surfaces:          w.surfaces,
		Running:           w.running,
		Phases:            progress.NewPhases(native.FakeSnapshots{}),
		Terminal:          w.Terminal,
		ForSurface:        w.transport.ForSurface,
		WatchExit:         conn.NewApiserveWatch(w.Conns).Exit,
		ExitUnlessAnother: handing.ExitUnlessAnother,
		Exits:             w.Exits,
	})
	w.view = native.NewView(holds, w.Live, w.attached, w.background, handing.ExitUnlessAnother, w.attach.Attach, w.detach.Detach)
}

func TestNativeViewShowHandsTheAPIProcessOver(t *testing.T) {
	w := newNativeWorld(t, []string{"codex", "resume"})

	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.Len(t, w.Terminal.Created, 1)
	require.Equal(t, []string{"codex", "resume", nativeSession}, w.Terminal.Created[0])
	require.True(t, w.conn.Detached())
	_, connected := w.Conns.Get(nativeRunner)
	require.False(t, connected)
	view, showing := w.attached.Get(nativeRunner)
	require.True(t, showing)
	require.Equal(t, nativeView, view.TerminalSessionID)
	require.Equal(t, nativeSession, view.Template.Session)
	require.Equal(t, model.SurfaceTerminal, w.surfaces.Get(nativeRunner))
	require.Empty(t, w.Exits.Reconciled)
}

func TestNativeViewShowIsIdempotentWhileShowing(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.Len(t, w.Terminal.Created, 1)
}

func TestNativeViewShowWithoutASettledRunnerDoesNothing(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})

	require.NoError(t, w.view.Show(t.Context(), "other"))

	require.Empty(t, w.Terminal.Created)
}

func TestNativeViewHideReturnsTheProcessToTheAPI(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.NoError(t, w.view.Hide(t.Context(), nativeThread))

	require.Equal(t, []string{nativeView}, w.Terminal.Terminate)
	require.Equal(t, []string{nativeRunner}, w.transport.reconnected)
	_, showing := w.attached.Get(nativeRunner)
	require.False(t, showing)
	require.Equal(t, model.SurfaceChat, w.surfaces.Get(nativeRunner))
}

func TestNativeViewHideWithoutANativeViewDoesNothing(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})

	require.NoError(t, w.view.Hide(t.Context(), nativeThread))

	require.Empty(t, w.Terminal.Terminate)
	require.Empty(t, w.transport.reconnected)
}

func TestNativeViewReturnsToTheAPIWhenTheNativeViewExits(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	w.Terminal.exit()
	<-w.done

	require.Equal(t, []string{nativeRunner}, w.transport.reconnected)
	_, showing := w.attached.Get(nativeRunner)
	require.False(t, showing)
}

func TestNativeViewEndsAnEndingRunnerWhenItsNativeViewExits(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))
	w.attached.Drop(nativeRunner)
	_, marked := w.Live.MarkExiting(nativeRunner, model.AgentExitDisplaced)
	require.True(t, marked)

	w.Terminal.exit()
	<-w.done

	require.Equal(t, []string{nativeRunner}, w.Exits.Reconciled)
}
