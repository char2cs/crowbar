package attachment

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

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type attaching struct {
	conns             registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	attached          binding.Attached[*spawn.AliasDescriptor]
	surfaces          presence.Surfaces
	running           presence.Running
	terminal          terminalport.Host
	bin               env.BinPath
	ledger            ledgerport.Ledger
	getRecord         func(ctx context.Context, id string) (record.Record, error)
	attachArgv        func(d *spawn.AliasDescriptor, tctx template.Values) []string
	handOver          func(runnerID string)
	exitUnlessAnother func(ctx context.Context, runnerID string)
	touch             progress.Snapshots
}

func NewAttach(
	deps AttachDeps,
) Attach {
	return &attaching{
		conns: deps.Conns, attached: deps.Attached, surfaces: deps.Surfaces, running: deps.Running, terminal: deps.Terminal, bin: deps.Bin,
		ledger: deps.Ledger, getRecord: deps.GetRecord, attachArgv: deps.AttachArgv, handOver: deps.HandOver, exitUnlessAnother: deps.ExitUnlessAnother, touch: deps.Touch,
	}
}

func (a *attaching) Attach(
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

func (a *attaching) plan(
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
	argv = a.attachArgv(conn.Agent, tctx)
	return argv, tctx, len(argv) > 0, nil
}

func (a *attaching) Fork(
	ctx context.Context,
	runner model.Runner,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	tctx template.Values,
	argv []string,
	onExit func(int, string),
) error {
	rec, err := a.getRecord(ctx, runner.CurrentChatID)
	if err != nil {
		return fmt.Errorf("lifecycle: show native view: %w", err)
	}
	a.handOver(runner.ID)
	a.conns.Drop(runner.ID)
	resolved := append([]string{a.bin.Resolve(argv[0])}, argv[1:]...)
	owner := terminalport.Owner{SpaceID: rec.SpaceID, ThreadID: rec.ID}
	environ := append(os.Environ(), tctx.Tools.Env...)
	sessionID, err := a.terminal.CreateCommand(ctx, owner, tctx.Cwd, resolved, environ, onExit)
	if err != nil {
		a.exitUnlessAnother(ctx, runner.ID)
		return fmt.Errorf("lifecycle: show native view: fork native view: %w", err)
	}
	a.attached.Set(runner.ID, binding.AttachedView[*spawn.AliasDescriptor]{
		TerminalSessionID: sessionID, Agent: conn.Agent, Template: tctx,
	})
	a.surfaces.Set(runner.ID, model.SurfaceTerminal)
	a.touch.Touch(ctx, runner.CurrentChatID)
	return nil
}
