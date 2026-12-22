package tui

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

const (
	stepTUIBoot = "tui_boot"
	stepTurn    = "turn"
	pollEvery   = 250 * time.Millisecond
	screenTail  = 240
	parkedWhy   = "the CLI is parked on a prompt only a person answers (first-run setup, login or folder trust); log the CLI in once, or rerun with --cwd set to a directory it trusts"
)

func Boot(
	ctx context.Context,
	l Host,
) []step.Outcome {
	start := time.Now()
	tmp, err := l.TmpDir("boot")
	if err != nil {
		return []step.Outcome{step.Fail(stepTUIBoot, err.Error())}
	}
	terminal, err := l.Spawn(ctx, tmp, nil)
	if err != nil {
		return []step.Outcome{step.Fail(stepTUIBoot, err.Error())}
	}
	defer terminal.Close()
	booted, parked := watchBoot(ctx, l, terminal)
	booted.Elapsed = time.Since(start)
	if booted.Status == step.StatusFail {
		return []step.Outcome{booted}
	}
	if parked {
		return []step.Outcome{booted, step.Skip(stepHooks, parkedWhy), step.Skip(stepTurn, parkedWhy)}
	}
	turn := turn(ctx, l, terminal)
	return []step.Outcome{booted, hookStep(l), turn}
}

func watchBoot(
	ctx context.Context,
	l Host,
	terminal *process.Term,
) (
	stepValue step.Outcome,
	parked bool,
) {
	deadline := time.Now().Add(l.Options().BootWindow)
	for time.Now().Before(deadline) {
		if ended, code := terminal.Exited(pollEvery); ended {
			return step.Fail(stepTUIBoot, fmt.Sprintf("exited %d during boot: %s", code, process.Tail(terminal.Text(), screenTail))), false
		}
		if ctx.Err() != nil {
			return step.Fail(stepTUIBoot, ctx.Err().Error()), false
		}
		if prompt, matched := l.Runtime().Screens.MatchTerminalPrompt(terminal.Text()); matched {
			return step.Warn(stepTUIBoot, fmt.Sprintf("up, but parked on a %s prompt: %s", promptName(prompt.Kind), process.Tail(terminal.Text(), screenTail))), true
		}
	}
	return step.Pass(stepTUIBoot, fmt.Sprintf("up for %s with no blocking prompt", l.Options().BootWindow)), false
}

func promptName(kind string) string {
	if kind == "" {
		return "terminal"
	}
	return fmt.Sprintf("%q", kind)
}
