package process

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type terminating struct {
	terminal terminalport.Host
	attached binding.Attached[*spawn.AliasDescriptor]
	conns    registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	live     table.Table[runnerexit.Exit]
	exits    runnerdep.Exits
}

func NewEnding(
	terminal terminalport.Host,
	attached binding.Attached[*spawn.AliasDescriptor],
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	live table.Table[runnerexit.Exit],
	exits runnerdep.Exits,
) (
	ending Ending,
	displacing Displacing,
	closing Closing,
) {
	impl := &terminating{terminal: terminal, attached: attached, conns: conns, live: live, exits: exits}
	ending, displacing, closing = impl, impl, impl
	return ending, displacing, closing
}

func (e *terminating) EndProcesses(
	ctx context.Context,
	runner model.Runner,
) (
	ptyExits bool,
	err error,
) {
	if runner.TerminalSession != "" {
		err = e.terminal.TerminateGraceful(ctx, runner.TerminalSession)
		if err != nil && !errors.Is(err, terminalport.ErrSessionNotFound) {
			return false, fmt.Errorf("terminate outgoing terminal %s: %w", runner.TerminalSession, err)
		}
		ptyExits = err == nil
	}
	e.endNativeView(ctx, runner.ID)
	e.conns.Drop(runner.ID)
	return ptyExits, nil
}

func (e *terminating) endNativeView(
	ctx context.Context,
	runnerID string,
) {
	view, ok := e.attached.Get(runnerID)
	if !ok {
		return
	}
	e.attached.Drop(runnerID)
	err := e.terminal.TerminateGraceful(ctx, view.TerminalSessionID)
	if err != nil && !errors.Is(err, terminalport.ErrSessionNotFound) {
		slog.WarnContext(ctx, "lifecycle: end runner: terminate native view (best-effort, continuing)",
			"runner_id", runnerID, "terminal_session_id", view.TerminalSessionID, "err", err)
	}
}

func (e *terminating) Quit(
	ctx context.Context,
	runner model.Runner,
	cause string,
) error {
	exited, err := e.Retire(ctx, runner, cause)
	if err != nil || exited == nil {
		return err
	}
	select {
	case <-exited:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("lifecycle: wait for runner %s to exit: %w", runner.ID, ctx.Err())
	}
}

func (e *terminating) Retire(
	ctx context.Context,
	runner model.Runner,
	cause string,
) (
	exited <-chan struct{},
	err error,
) {
	exited, ok := e.MarkEnding(runner, cause)
	if !ok {
		return nil, nil
	}
	if err = e.EndMarked(ctx, runner); err != nil {
		return nil, err
	}
	return exited, nil
}

func (e *terminating) EndMarked(
	ctx context.Context,
	runner model.Runner,
) error {
	ptyExits, err := e.EndProcesses(ctx, runner)
	if err != nil {
		e.live.KeepLive(runner.ID)
		return err
	}
	if !ptyExits {
		e.exits.EndUnheld(ctx, runner.ID)
	}
	return nil
}

func (e *terminating) MarkOutgoingEnding(
	threadID string,
) {
	if runner, ok := e.live.ByThread(threadID); ok {
		e.live.MarkExiting(runner.ID, model.AgentExitDisplaced)
	}
}

func (e *terminating) QuitOutgoingCLI(
	ctx context.Context,
	threadID string,
) error {
	runner, ok := e.live.ByThread(threadID)
	if !ok {
		return nil
	}
	if err := e.Quit(ctx, runner, model.AgentExitDisplaced); err != nil {
		return fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	return nil
}

func (e *terminating) MarkEnding(
	runner model.Runner,
	cause string,
) (
	exited <-chan struct{},
	ok bool,
) {
	e.live.InTurnOrder(runner.CurrentChatID, func() {
		exited, ok = e.live.MarkExiting(runner.ID, cause)
	})
	return exited, ok
}

func (e *terminating) ClaimEnd(
	runnerID string,
) (
	claim table.Claim[runnerexit.Exit],
	ok bool,
) {
	runner, ok := e.live.ByRunner(runnerID)
	if !ok {
		return table.Claim[runnerexit.Exit]{}, false
	}
	e.live.InTurnOrder(runner.CurrentChatID, func() {
		claim, ok = e.live.ClaimExit(runnerID)
	})
	return claim, ok
}
