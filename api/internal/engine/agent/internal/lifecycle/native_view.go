package lifecycle

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	threadattached "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
	threadbackground "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

type NativeView struct {
	holds      *threadhold.Holds
	live       *RunnerLive
	attached   *threadattached.Attached[*spawn.AliasDescriptor]
	background *threadbackground.Background
	handover   *ProcessHandover
	attach     *NativeAttach
	detach     *NativeDetach
}

func NewNativeView(
	holds *threadhold.Holds,
	live *RunnerLive,
	attached *threadattached.Attached[*spawn.AliasDescriptor],
	background *threadbackground.Background,
	handover *ProcessHandover,
	attach *NativeAttach,
	detach *NativeDetach,
) *NativeView {
	return &NativeView{
		holds: holds, live: live, attached: attached, background: background, handover: handover,
		attach: attach, detach: detach,
	}
}

func (v *NativeView) Show(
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
	return v.attach.Attach(ctx, runner, v.onExit(threadID, runner.ID))
}

func (v *NativeView) Hide(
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

func (v *NativeView) onExit(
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

func (v *NativeView) exited(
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
