package agent

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	threadbackground "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
)

type offLockEnder struct {
	ender      *lifecycle.ProcessEnder
	background *threadbackground.Background
}

func (o offLockEnder) EndOffLock(
	ctx context.Context,
	runner session.Runner,
	cause string,
) {
	if _, marked := o.ender.MarkEnding(runner, cause); !marked {
		return
	}
	o.background.Run(ctx, func(ctx context.Context) {
		if err := o.ender.EndMarked(ctx, runner); err != nil {
			slog.WarnContext(ctx, "agent: end a CLI off its thread's session", "runner_id", runner.ID, "err", err)
		}
	})
}
