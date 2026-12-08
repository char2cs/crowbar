package conform

import (
	"context"
	"fmt"
	"time"
)

const (
	stepTUIBoot = "tui_boot"
	stepTurn    = "turn"
	pollEvery   = 250 * time.Millisecond
	screenTail  = 240
	parkedWhy   = "the CLI is parked on a prompt only a person answers (first-run setup, login or folder trust); log the CLI in once, or rerun with --cwd set to a directory it trusts"
)

func (l *live) boot(ctx context.Context) []Step {
	start := time.Now()
	tmp, err := l.tmpDir("boot")
	if err != nil {
		return []Step{fail(stepTUIBoot, err.Error())}
	}
	terminal, err := l.spawn(ctx, tmp, nil)
	if err != nil {
		return []Step{fail(stepTUIBoot, err.Error())}
	}
	defer terminal.close()
	booted, parked := l.watchBoot(ctx, terminal)
	booted.Elapsed = time.Since(start)
	if booted.Status == StatusFail {
		return []Step{booted}
	}
	if parked {
		return []Step{booted, skip(stepHooks, parkedWhy), skip(stepTurn, parkedWhy)}
	}
	turn := l.turn(ctx, terminal)
	return []Step{booted, l.hookStep(), turn}
}

func (l *live) watchBoot(
	ctx context.Context,
	terminal *term,
) (
	step Step,
	parked bool,
) {
	deadline := time.Now().Add(l.opts.BootWindow)
	for time.Now().Before(deadline) {
		if ended, code := terminal.exited(pollEvery); ended {
			return fail(stepTUIBoot, fmt.Sprintf("exited %d during boot: %s", code, tail(terminal.text(), screenTail))), false
		}
		if ctx.Err() != nil {
			return fail(stepTUIBoot, ctx.Err().Error()), false
		}
		if prompt, matched := l.runtime.Screens.MatchTerminalPrompt(terminal.text()); matched {
			return warn(stepTUIBoot, fmt.Sprintf("up, but parked on a %s prompt: %s", promptName(prompt.Kind), tail(terminal.text(), screenTail))), true
		}
	}
	return pass(stepTUIBoot, fmt.Sprintf("up for %s with no blocking prompt", l.opts.BootWindow)), false
}

func promptName(kind string) string {
	if kind == "" {
		return "terminal"
	}
	return fmt.Sprintf("%q", kind)
}
