package spawnrun

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnFailure interface {
	Record(
		ctx context.Context,
		threadID string,
		runnerID string,
		spawnErr error,
	)
}

type spawnFailure struct {
	store  port.Ledger
	live   table.Table[runlive.RunnerExit]
	ender  process.Closing
	losses runnerdep.Losses
	touch  progress.Snapshots
}

func NewSpawnFailure(
	store port.Ledger,
	live table.Table[runlive.RunnerExit],
	ender process.Closing,
	losses runnerdep.Losses,
	touch progress.Snapshots,
) SpawnFailure {
	return &spawnFailure{store: store, live: live, ender: ender, losses: losses, touch: touch}
}

func (f *spawnFailure) Record(
	ctx context.Context,
	threadID string,
	runnerID string,
	spawnErr error,
) {
	if spawnErr == nil || errors.Is(spawnErr, spawnport.ErrProviderExitedDuringStartup) {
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
	exited := runner.Exited{RunnerID: runnerID, Reason: reason, Detail: detail}
	_, _, err := f.store.Do(context.WithoutCancel(ctx), threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return runner.Exit(st, exited, prompt.ReasonDeliveryFailed)
	})
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: record a failed spawn", "thread_id", threadID, "runner_id", runnerID, "err", err)
	}
	slog.InfoContext(ctx, "lifecycle: runner ended", "component", "runner", "thread", threadID, "reason", reason)
	f.touch.Touch(ctx, threadID)
}
