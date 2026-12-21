package native

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type viewing struct {
	holds             lease.Holds
	live              table.Table[runlive.RunnerExit]
	attached          binding.Attached[*spawn.AliasDescriptor]
	background        presence.Background
	exitUnlessAnother func(ctx context.Context, runnerID string)
	attach            func(ctx context.Context, runner model.Runner, onExit func(int, string)) error
	detach            func(ctx context.Context, hold lease.Hold, runner model.Runner, view binding.AttachedView[*spawn.AliasDescriptor]) error
}

func NewView(
	holds lease.Holds,
	live table.Table[runlive.RunnerExit],
	attached binding.Attached[*spawn.AliasDescriptor],
	background presence.Background,
	exitUnlessAnother func(ctx context.Context, runnerID string),
	attach func(ctx context.Context, runner model.Runner, onExit func(int, string)) error,
	detach func(ctx context.Context, hold lease.Hold, runner model.Runner, view binding.AttachedView[*spawn.AliasDescriptor]) error,
) View {
	return &viewing{
		holds: holds, live: live, attached: attached, background: background, exitUnlessAnother: exitUnlessAnother,
		attach: attach, detach: detach,
	}
}

func (v *viewing) Show(
	ctx context.Context,
	threadID string,
) error {
	hold, _, err := v.holds.Acquire(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: show native viewing: %w", err)
	}
	defer hold.Release()
	runner, settled := v.live.Settled(threadID)
	if !settled {
		return nil
	}
	if _, showing := v.attached.Get(runner.ID); showing {
		return nil
	}
	return v.attach(ctx, runner, v.onExit(ctx, threadID, runner.ID))
}

func (v *viewing) Hide(
	ctx context.Context,
	threadID string,
) error {
	hold, _, err := v.holds.Acquire(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: hide native viewing: %w", err)
	}
	defer hold.Release()
	runner, settled := v.live.Settled(threadID)
	if !settled {
		return nil
	}
	viewing, showing := v.attached.Get(runner.ID)
	if !showing {
		return nil
	}
	return v.detach(ctx, hold, runner, viewing)
}

func (v *viewing) onExit(
	ctx context.Context,
	threadID string,
	runnerID string,
) (
	hook func(int, string),
) {
	return func(
		int,
		string,
	) {
		v.background.Run(context.WithoutCancel(ctx), func(ctx context.Context) {
			v.exited(ctx, threadID, runnerID)
		})
	}
}

func (v *viewing) exited(
	ctx context.Context,
	threadID string,
	runnerID string,
) {
	if _, showing := v.attached.Get(runnerID); showing {
		if err := v.Hide(ctx, threadID); err != nil {
			slog.ErrorContext(ctx, "lifecycle: native viewing exited: switch back to api transport (best-effort)",
				"thread_id", threadID, "runner_id", runnerID, "err", err)
		}
		return
	}
	hold, _, err := v.holds.Acquire(ctx, threadID)
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: native viewing exited: hold the thread", "thread_id", threadID, "err", err)
		return
	}
	defer hold.Release()
	if _, live := v.live.Unending(runnerID); !live {
		v.exitUnlessAnother(ctx, runnerID)
	}
}
