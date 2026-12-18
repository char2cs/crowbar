package process

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Ender struct {
	Terminal port.Terminal
	attached *thread.LiveAttached[*spawn.AliasDescriptor]
	Conns    *live.RunnerConns
	Live     *live.RunnerLive
	Exits    live.RunnerExits
}

func NewEnder(
	terminal port.Terminal,
	attached *thread.LiveAttached[*spawn.AliasDescriptor],
	conns *live.RunnerConns,
	live *live.RunnerLive,
	exits live.RunnerExits,
) *Ender {
	return &Ender{Terminal: terminal, attached: attached, Conns: conns, Live: live, Exits: exits}
}

func (e *Ender) EndProcesses(
	ctx context.Context,
	runner model.Runner,
) (
	ptyExits bool,
	err error,
) {
	if runner.TerminalSession != "" {
		err = e.Terminal.TerminateGraceful(ctx, runner.TerminalSession)
		if err != nil && !errors.Is(err, port.ErrTerminalSessionNotFound) {
			return false, fmt.Errorf("terminate outgoing terminal %s: %w", runner.TerminalSession, err)
		}
		ptyExits = err == nil
	}
	e.endNativeView(ctx, runner.ID)
	e.Conns.Drop(runner.ID)
	return ptyExits, nil
}

func (e *Ender) endNativeView(
	ctx context.Context,
	runnerID string,
) {
	view, ok := e.attached.Get(runnerID)
	if !ok {
		return
	}
	e.attached.Drop(runnerID)
	err := e.Terminal.TerminateGraceful(ctx, view.TerminalSessionID)
	if err != nil && !errors.Is(err, port.ErrTerminalSessionNotFound) {
		slog.WarnContext(ctx, "lifecycle: end runner: terminate native view (best-effort, continuing)",
			"runner_id", runnerID, "terminal_session_id", view.TerminalSessionID, "err", err)
	}
}

func (e *Ender) Quit(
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

func (e *Ender) Retire(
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

func (e *Ender) EndMarked(
	ctx context.Context,
	runner model.Runner,
) error {
	ptyExits, err := e.EndProcesses(ctx, runner)
	if err != nil {
		e.Live.KeepLive(runner.ID)
		return err
	}
	if !ptyExits {
		e.Exits.EndUnheld(ctx, runner.ID)
	}
	return nil
}

func (e *Ender) MarkOutgoingEnding(
	threadID string,
) {
	if runner, ok := e.Live.ByThread(threadID); ok {
		e.Live.MarkExiting(runner.ID, model.AgentExitDisplaced)
	}
}

func (e *Ender) QuitOutgoingCLI(
	ctx context.Context,
	threadID string,
) error {
	runner, ok := e.Live.ByThread(threadID)
	if !ok {
		return nil
	}
	if err := e.Quit(ctx, runner, model.AgentExitDisplaced); err != nil {
		return fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	return nil
}

func (e *Ender) MarkEnding(
	runner model.Runner,
	cause string,
) (
	exited <-chan struct{},
	ok bool,
) {
	e.Live.InTurnOrder(runner.CurrentChatID, func() {
		exited, ok = e.Live.MarkExiting(runner.ID, cause)
	})
	return exited, ok
}

func (e *Ender) ClaimEnd(
	runnerID string,
) (
	claim thread.LiveClaim[live.RunnerExit],
	ok bool,
) {
	runner, ok := e.Live.ByRunner(runnerID)
	if !ok {
		return thread.LiveClaim[live.RunnerExit]{}, false
	}
	e.Live.InTurnOrder(runner.CurrentChatID, func() {
		claim, ok = e.Live.ClaimExit(runnerID)
	})
	return claim, ok
}
