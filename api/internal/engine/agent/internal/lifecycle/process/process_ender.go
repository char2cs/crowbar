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

type Ender interface {
	EndProcesses(
		ctx context.Context,
		runner model.Runner,
	) (
		ptyExits bool,
		err error,
	)
	Quit(
		ctx context.Context,
		runner model.Runner,
		cause string,
	) error

	Retire(
		ctx context.Context,
		runner model.Runner,
		cause string,
	) (
		exited <-chan struct{},
		err error,
	)
	EndMarked(
		ctx context.Context,
		runner model.Runner,
	) error

	MarkOutgoingEnding(
		threadID string,
	)
	QuitOutgoingCLI(
		ctx context.Context,
		threadID string,
	) error

	MarkEnding(
		runner model.Runner,
		cause string,
	) (
		exited <-chan struct{},
		ok bool,
	)
	ClaimEnd(
		runnerID string,
	) (
		claim thread.LiveClaim[live.RunnerExit],
		ok bool,
	)
}

type ender struct {
	terminal port.Terminal
	attached *thread.LiveAttached[*spawn.AliasDescriptor]
	conns    *live.RunnerConns
	live     *live.RunnerLive
	exits    live.RunnerExits
}

func NewEnder(
	terminal port.Terminal,
	attached *thread.LiveAttached[*spawn.AliasDescriptor],
	conns *live.RunnerConns,
	live *live.RunnerLive,
	exits live.RunnerExits,
) Ender {
	return &ender{terminal: terminal, attached: attached, conns: conns, live: live, exits: exits}
}

func (e *ender) EndProcesses(
	ctx context.Context,
	runner model.Runner,
) (
	ptyExits bool,
	err error,
) {
	if runner.TerminalSession != "" {
		err = e.terminal.TerminateGraceful(ctx, runner.TerminalSession)
		if err != nil && !errors.Is(err, port.ErrTerminalSessionNotFound) {
			return false, fmt.Errorf("terminate outgoing terminal %s: %w", runner.TerminalSession, err)
		}
		ptyExits = err == nil
	}
	e.endNativeView(ctx, runner.ID)
	e.conns.Drop(runner.ID)
	return ptyExits, nil
}

func (e *ender) endNativeView(
	ctx context.Context,
	runnerID string,
) {
	view, ok := e.attached.Get(runnerID)
	if !ok {
		return
	}
	e.attached.Drop(runnerID)
	err := e.terminal.TerminateGraceful(ctx, view.TerminalSessionID)
	if err != nil && !errors.Is(err, port.ErrTerminalSessionNotFound) {
		slog.WarnContext(ctx, "lifecycle: end runner: terminate native view (best-effort, continuing)",
			"runner_id", runnerID, "terminal_session_id", view.TerminalSessionID, "err", err)
	}
}

func (e *ender) Quit(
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

func (e *ender) Retire(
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

func (e *ender) EndMarked(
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

func (e *ender) MarkOutgoingEnding(
	threadID string,
) {
	if runner, ok := e.live.ByThread(threadID); ok {
		e.live.MarkExiting(runner.ID, model.AgentExitDisplaced)
	}
}

func (e *ender) QuitOutgoingCLI(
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

func (e *ender) MarkEnding(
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

func (e *ender) ClaimEnd(
	runnerID string,
) (
	claim thread.LiveClaim[live.RunnerExit],
	ok bool,
) {
	runner, ok := e.live.ByRunner(runnerID)
	if !ok {
		return thread.LiveClaim[live.RunnerExit]{}, false
	}
	e.live.InTurnOrder(runner.CurrentChatID, func() {
		claim, ok = e.live.ClaimExit(runnerID)
	})
	return claim, ok
}
