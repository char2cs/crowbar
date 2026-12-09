package lifecycle

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnFailure struct {
	store  port.Ledger
	live   *RunnerLive
	ender  *ProcessEnder
	losses *ResumeLosses
	touch  thread.LiveSnapshots
}

func NewSpawnFailure(
	store port.Ledger,
	live *RunnerLive,
	ender *ProcessEnder,
	losses *ResumeLosses,
	touch thread.LiveSnapshots,
) *SpawnFailure {
	return &SpawnFailure{store: store, live: live, ender: ender, losses: losses, touch: touch}
}

func (f *SpawnFailure) Record(
	ctx context.Context,
	threadID string,
	runnerID string,
	spawnErr error,
) {
	if spawnErr == nil || errors.Is(spawnErr, ErrProviderExitedDuringStartup) {
		return
	}
	claim, _ := f.ender.ClaimEnd(runnerID)
	f.live.Remove(runnerID)
	f.losses.LoseRefusedExit(ctx, runnerID, claim.Exit)
	if errors.Is(spawnErr, context.Canceled) {
		return
	}
	if _, live := f.live.ByThread(threadID); live {
		return
	}
	reason, detail := model.AgentExitSpawnFailed, FailureDetail(spawnErr)
	if errors.Is(spawnErr, protocol.ErrApidriverSessionLost) {
		reason, detail = model.AgentExitResumeFailed, ""
	}
	exited := transcript.AliasLedgerRunnerExited{RunnerID: runnerID, Reason: reason, Detail: detail}
	_, _, err := f.store.Do(context.WithoutCancel(ctx), threadID, func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	) {
		return transcript.LedgerExit(st, exited, transcript.LedgerReasonDeliveryFailed)
	})
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: record a failed spawn", "thread_id", threadID, "runner_id", runnerID, "err", err)
	}
	slog.InfoContext(ctx, "lifecycle: runner ended", "component", "runner", "thread", threadID, "reason", reason)
	f.touch.Touch(ctx, threadID)
}
