package native

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Attach interface {
	Attach(
		ctx context.Context,
		runner model.Runner,
		onExit func(int, string),
	) error

	Fork(
		ctx context.Context,
		runner model.Runner,
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
		tctx template.Values,
		argv []string,
		onExit func(int, string),
	) error
}

type attach struct {
	conns     registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	attached  binding.Attached[*spawn.AliasDescriptor]
	surfaces  presence.Surfaces
	running   presence.Running
	terminal  port.Terminal
	bin       port.BinPath
	ledger    port.Ledger
	records   ViewRecords
	transport ViewTransport
	handover  process.Handover
	touch     progress.Snapshots
}

func NewAttach(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	attached binding.Attached[*spawn.AliasDescriptor],
	surfaces presence.Surfaces,
	running presence.Running,
	terminal port.Terminal,
	bin port.BinPath,
	ledger port.Ledger,
	records ViewRecords,
	transport ViewTransport,
	handover process.Handover,
	touch progress.Snapshots,
) Attach {
	return &attach{
		conns: conns, attached: attached, surfaces: surfaces, running: running, terminal: terminal, bin: bin,
		ledger: ledger, records: records, transport: transport, handover: handover, touch: touch,
	}
}

func (a *attach) Attach(
	ctx context.Context,
	runner model.Runner,
	onExit func(int, string),
) error {
	conn, connected := a.conns.Get(runner.ID)
	if !connected {
		return nil
	}
	if err := presence.RequireIdle(a.running, runner.CurrentChatID); err != nil {
		return fmt.Errorf("lifecycle: show native view: %w", err)
	}
	argv, tctx, attachable, err := a.plan(ctx, runner, conn)
	if err != nil || !attachable {
		return err
	}
	return a.Fork(ctx, runner, conn, tctx, argv, onExit)
}

func (a *attach) plan(
	ctx context.Context,
	runner model.Runner,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
) (
	argv []string,
	tctx template.Values,
	attachable bool,
	err error,
) {
	state, err := a.ledger.State(ctx, runner.CurrentChatID)
	if err != nil {
		return nil, tctx, false, fmt.Errorf("lifecycle: show native view: %w", err)
	}
	conversation, _ := state.Conversation(runner.ProviderID)
	if !conversation.Resumable() {
		return nil, tctx, false, nil
	}
	tctx = conn.Template
	tctx.Session = conversation.SessionID
	argv = a.transport.AttachArgv(conn.Agent, tctx)
	return argv, tctx, len(argv) > 0, nil
}

func (a *attach) Fork(
	ctx context.Context,
	runner model.Runner,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	tctx template.Values,
	argv []string,
	onExit func(int, string),
) error {
	record, err := a.records.Get(ctx, runner.CurrentChatID)
	if err != nil {
		return fmt.Errorf("lifecycle: show native view: %w", err)
	}
	a.handover.HandOver(runner.ID)
	a.conns.Drop(runner.ID)
	resolved := append([]string{a.bin.Resolve(argv[0])}, argv[1:]...)
	sessionID, err := a.terminal.CreateCommand(ctx, record.SpaceID, tctx.Cwd, resolved, os.Environ(), onExit)
	if err != nil {
		a.handover.ExitUnlessAnother(ctx, runner.ID)
		return fmt.Errorf("lifecycle: show native view: fork native view: %w", err)
	}
	a.attached.Set(runner.ID, binding.AttachedView[*spawn.AliasDescriptor]{
		TerminalSessionID: sessionID, Agent: conn.Agent, Template: tctx,
	})
	a.surfaces.Set(runner.ID, model.SurfaceTerminal)
	a.touch.Touch(ctx, runner.CurrentChatID)
	return nil
}
