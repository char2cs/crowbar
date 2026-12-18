package spawnrun

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnFailure struct {
	Store  port.Ledger
	Live   *live.RunnerLive
	ender  *process.Ender
	losses *resume.Losses
	touch  thread.LiveSnapshots
}

func NewSpawnFailure(
	store port.Ledger,
	live *live.RunnerLive,
	ender *process.Ender,
	losses *resume.Losses,
	touch thread.LiveSnapshots,
) *SpawnFailure {
	return &SpawnFailure{Store: store, Live: live, ender: ender, losses: losses, touch: touch}
}

func (f *SpawnFailure) Record(
	ctx context.Context,
	threadID string,
	runnerID string,
	spawnErr error,
) {
	if spawnErr == nil || errors.Is(spawnErr, spawnport.ErrProviderExitedDuringStartup) {
		return
	}
	claim, _ := f.ender.ClaimEnd(runnerID)
	f.Live.Remove(runnerID)
	f.losses.LoseRefusedExit(ctx, runnerID, claim.Exit)
	if errors.Is(spawnErr, context.Canceled) {
		return
	}
	if _, live := f.Live.ByThread(threadID); live {
		return
	}
	reason, detail := model.AgentExitSpawnFailed, apiproc.FailureDetail(spawnErr)
	if errors.Is(spawnErr, protocol.ErrApidriverSessionLost) {
		reason, detail = model.AgentExitResumeFailed, ""
	}
	exited := ledger.RunnerExited{RunnerID: runnerID, Reason: reason, Detail: detail}
	_, _, err := f.Store.Do(context.WithoutCancel(ctx), threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return ledger.Exit(st, exited, ledger.ReasonDeliveryFailed)
	})
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: record a failed spawn", "thread_id", threadID, "runner_id", runnerID, "err", err)
	}
	slog.InfoContext(ctx, "lifecycle: runner ended", "component", "runner", "thread", threadID, "reason", reason)
	f.touch.Touch(ctx, threadID)
}
