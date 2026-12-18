package native

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Attach struct {
	Conns     *live.RunnerConns
	attached  *thread.LiveAttached[*spawn.AliasDescriptor]
	surfaces  *thread.LiveSurfaces
	running   *thread.LiveRunning
	Terminal  port.Terminal
	bin       port.BinPath
	ledger    port.Ledger
	Records   ViewRecords
	transport ViewTransport
	handover  *process.Handover
	touch     thread.LiveSnapshots
}

func NewAttach(
	conns *live.RunnerConns,
	attached *thread.LiveAttached[*spawn.AliasDescriptor],
	surfaces *thread.LiveSurfaces,
	running *thread.LiveRunning,
	terminal port.Terminal,
	bin port.BinPath,
	ledger port.Ledger,
	records ViewRecords,
	transport ViewTransport,
	handover *process.Handover,
	touch thread.LiveSnapshots,
) *Attach {
	return &Attach{
		Conns: conns, attached: attached, surfaces: surfaces, running: running, Terminal: terminal, bin: bin,
		ledger: ledger, Records: records, transport: transport, handover: handover, touch: touch,
	}
}

func (a *Attach) Attach(
	ctx context.Context,
	runner model.Runner,
	onExit func(int, string),
) error {
	conn, connected := a.Conns.Get(runner.ID)
	if !connected {
		return nil
	}
	if err := a.running.RequireIdle(runner.CurrentChatID); err != nil {
		return fmt.Errorf("lifecycle: show native view: %w", err)
	}
	argv, tctx, attachable, err := a.plan(ctx, runner, conn)
	if err != nil || !attachable {
		return err
	}
	return a.Fork(ctx, runner, conn, tctx, argv, onExit)
}

func (a *Attach) plan(
	ctx context.Context,
	runner model.Runner,
	conn *live.RunnerConn,
) (
	argv []string,
	tctx model.TemplateCtx,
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

func (a *Attach) Fork(
	ctx context.Context,
	runner model.Runner,
	conn *live.RunnerConn,
	tctx model.TemplateCtx,
	argv []string,
	onExit func(int, string),
) error {
	record, err := a.Records.Get(ctx, runner.CurrentChatID)
	if err != nil {
		return fmt.Errorf("lifecycle: show native view: %w", err)
	}
	a.handover.HandOver(runner.ID)
	a.Conns.Drop(runner.ID)
	resolved := append([]string{a.bin.Resolve(argv[0])}, argv[1:]...)
	sessionID, err := a.Terminal.CreateCommand(ctx, record.SpaceID, tctx.Cwd, resolved, os.Environ(), onExit)
	if err != nil {
		a.handover.ExitUnlessAnother(ctx, runner.ID)
		return fmt.Errorf("lifecycle: show native view: fork native view: %w", err)
	}
	a.attached.Set(runner.ID, thread.LiveAttachedView[*spawn.AliasDescriptor]{
		TerminalSessionID: sessionID, Agent: conn.Agent, Template: tctx,
	})
	a.surfaces.Set(runner.ID, model.SurfaceTerminal)
	a.touch.Touch(ctx, runner.CurrentChatID)
	return nil
}
