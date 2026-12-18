package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	threadattached "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ProcessEnder struct {
	terminal port.Terminal
	attached *threadattached.Attached[*spawn.AliasDescriptor]
	conns    *RunnerConns
	live     *RunnerLive
	exits    RunnerExits
}

func NewProcessEnder(
	terminal port.Terminal,
	attached *threadattached.Attached[*spawn.AliasDescriptor],
	conns *RunnerConns,
	live *RunnerLive,
	exits RunnerExits,
) *ProcessEnder {
	return &ProcessEnder{terminal: terminal, attached: attached, conns: conns, live: live, exits: exits}
}

func (e *ProcessEnder) EndProcesses(
	ctx context.Context,
	runner session.Runner,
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

func (e *ProcessEnder) endNativeView(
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

func (e *ProcessEnder) Quit(
	ctx context.Context,
	runner session.Runner,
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

func (e *ProcessEnder) Retire(
	ctx context.Context,
	runner session.Runner,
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

func (e *ProcessEnder) EndMarked(
	ctx context.Context,
	runner session.Runner,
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

func (e *ProcessEnder) MarkOutgoingEnding(
	threadID string,
) {
	if runner, ok := e.live.ByThread(threadID); ok {
		e.live.MarkExiting(runner.ID, exit.Displaced)
	}
}

func (e *ProcessEnder) QuitOutgoingCLI(
	ctx context.Context,
	threadID string,
) error {
	runner, ok := e.live.ByThread(threadID)
	if !ok {
		return nil
	}
	if err := e.Quit(ctx, runner, exit.Displaced); err != nil {
		return fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	return nil
}

func (e *ProcessEnder) MarkEnding(
	runner session.Runner,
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

func (e *ProcessEnder) ClaimEnd(
	runnerID string,
) (
	claim table.Claim[RunnerExit],
	ok bool,
) {
	runner, ok := e.live.ByRunner(runnerID)
	if !ok {
		return table.Claim[RunnerExit]{}, false
	}
	e.live.InTurnOrder(runner.CurrentChatID, func() {
		claim, ok = e.live.ClaimExit(runnerID)
	})
	return claim, ok
}
