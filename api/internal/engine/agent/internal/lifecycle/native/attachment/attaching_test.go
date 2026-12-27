package attachment_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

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
	Owners    []domainterminal.Owner
	Terminate []string
	Exits     []func(int, string)
	CreateErr error
}

func (n *nativeTerminal) CreateCommand(
	_ context.Context,
	owner domainterminal.Owner,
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
	n.Owners = append(n.Owners, owner)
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

type identityBin struct{}

func (identityBin) Resolve(
	name string,
) string {
	return name
}

type nativeExits struct {
	*attachment.FakeExits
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
	ledger     *attachment.FakeLedger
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
		Conns:      attachment.NewConns(),
		attached:   binding.NewAttached[*spawn.AliasDescriptor](),
		surfaces:   presence.NewSurfaces(),
		running:    presence.NewRunning(),
		background: presence.NewBackground(),
		Terminal:   &nativeTerminal{},
		transport:  &nativeTransport{argv: attachArgv, done: done},
		Exits:      &nativeExits{FakeExits: &attachment.FakeExits{}, done: done},
		ledger:     attachment.NewFakeLedger(),
	}
	t.Cleanup(w.background.Stop)
	w.seedSession(t)
	w.conn = attachment.NewConn(t)
	w.conn.Agent, w.conn.Template = attachment.ShippedDescriptor(t, "codex"), template.Values{Cwd: "/w"}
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
	records := &attachment.FakeRecords{Records: map[string]record.Record{nativeThread: {ID: nativeThread, SpaceID: "s1"}}}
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
		Touch:             attachment.FakeSnapshots{},
	})
	w.detach = attachment.NewDetach(attachment.DetachDeps{
		Live:              w.Live,
		Attached:          w.attached,
		Surfaces:          w.surfaces,
		Running:           w.running,
		Phases:            progress.NewPhases(attachment.FakeSnapshots{}),
		Terminal:          w.Terminal,
		ForSurface:        w.transport.ForSurface,
		WatchExit:         conn.NewApiserveWatch(w.Conns).Exit,
		ExitUnlessAnother: handing.ExitUnlessAnother,
		Exits:             w.Exits,
	})
	w.view = native.NewView(holds, w.Live, w.attached, w.background, handing.ExitUnlessAnother, w.attach.Attach, w.detach.Detach)
}

type attachCase struct {
	name       string
	turned     bool
	argv       []string
	busy       bool
	disconnect bool
	CreateErr  error
	wantErr    error
	wantFork   bool
	wantEnded  bool
}

func TestNativeAttachAttach(t *testing.T) {
	tests := []attachCase{
		{name: "forks the native view", turned: true, argv: []string{"codex", "resume"}, wantFork: true},
		{name: "no api connection", turned: true, argv: []string{"codex"}, disconnect: true},
		{name: "a turn runs", turned: true, argv: []string{"codex"}, busy: true, wantErr: record.ErrBusy},
		{name: "conversation has not turned", argv: []string{"codex"}},
		{name: "provider declares no attach", turned: true},
		{name: "fork fails", turned: true, argv: []string{"codex"}, CreateErr: errors.New("no pty"), wantErr: errors.New("no pty"), wantEnded: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attachAndVerify(t, tc)
		})
	}
}

func attachAndVerify(
	t *testing.T,
	tc attachCase,
) {
	t.Helper()
	w := newUnturnedNativeWorld(t, tc.argv)
	if tc.turned {
		w.seedTurn(t)
	}
	w.Terminal.CreateErr = tc.CreateErr
	if tc.busy {
		w.running.Begin(nativeThread)
	}
	if tc.disconnect {
		w.Conns.Drop(nativeRunner)
	}
	current, _ := w.Live.ByRunner(nativeRunner)

	err := w.attach.Attach(t.Context(), current, func(
		int,
		string,
	) {
	})

	requireAttachErr(t, tc.wantErr, err)
	_, showing := w.attached.Get(nativeRunner)
	require.Equal(t, tc.wantFork, showing)
	require.Equal(t, tc.wantFork || tc.wantEnded, w.conn.Detached())
	require.Equal(t, tc.wantEnded, len(w.Exits.Reconciled) == 1)
	if tc.wantFork {
		require.Equal(t, model.SurfaceTerminal, w.surfaces.Get(nativeRunner))
		require.Equal(t, nativeThread, w.Terminal.Owners[0].Key(), "the thread lists its agent's terminal")
	}
}

func requireAttachErr(
	t *testing.T,
	want error,
	got error,
) {
	t.Helper()
	if want == nil {
		require.NoError(t, got)
		return
	}
	require.ErrorContains(t, got, want.Error())
}
