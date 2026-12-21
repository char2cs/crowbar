package native

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type View interface {
	Show(
		ctx context.Context,
		threadID string,
	) error

	Hide(
		ctx context.Context,
		threadID string,
	) error

	OnExit(
		threadID string,
		runnerID string,
	) (
		hook func(int, string),
	)
}

type view struct {
	holds      lease.Holds
	live       table.Table[runlive.RunnerExit]
	attached   binding.Attached[*spawn.AliasDescriptor]
	background presence.Background
	handover   process.Handover
	attach     Attach
	detach     Detach
}

func NewView(
	holds lease.Holds,
	live table.Table[runlive.RunnerExit],
	attached binding.Attached[*spawn.AliasDescriptor],
	background presence.Background,
	handover process.Handover,
	attach Attach,
	detach Detach,
) View {
	return &view{
		holds: holds, live: live, attached: attached, background: background, handover: handover,
		attach: attach, detach: detach,
	}
}

func (v *view) Show(
	ctx context.Context,
	threadID string,
) error {
	hold, _, err := v.holds.Acquire(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: show native view: %w", err)
	}
	defer hold.Release()
	runner, settled := v.live.Settled(threadID)
	if !settled {
		return nil
	}
	if _, showing := v.attached.Get(runner.ID); showing {
		return nil
	}
	return v.attach.Attach(ctx, runner, v.OnExit(threadID, runner.ID))
}

func (v *view) Hide(
	ctx context.Context,
	threadID string,
) error {
	hold, _, err := v.holds.Acquire(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: hide native view: %w", err)
	}
	defer hold.Release()
	runner, settled := v.live.Settled(threadID)
	if !settled {
		return nil
	}
	view, showing := v.attached.Get(runner.ID)
	if !showing {
		return nil
	}
	return v.detach.Detach(ctx, hold, runner, view)
}

func (v *view) OnExit(
	threadID string,
	runnerID string,
) (
	hook func(int, string),
) {
	return func(
		int,
		string,
	) {
		v.background.Run(context.Background(), func(ctx context.Context) {
			v.exited(ctx, threadID, runnerID)
		})
	}
}

func (v *view) exited(
	ctx context.Context,
	threadID string,
	runnerID string,
) {
	if _, showing := v.attached.Get(runnerID); showing {
		if err := v.Hide(ctx, threadID); err != nil {
			slog.ErrorContext(ctx, "lifecycle: native view exited: switch back to api transport (best-effort)",
				"thread_id", threadID, "runner_id", runnerID, "err", err)
		}
		return
	}
	hold, _, err := v.holds.Acquire(ctx, threadID)
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: native view exited: hold the thread", "thread_id", threadID, "err", err)
		return
	}
	defer hold.Release()
	if _, live := v.live.Unending(runnerID); !live {
		v.handover.ExitUnlessAnother(ctx, runnerID)
	}
}
