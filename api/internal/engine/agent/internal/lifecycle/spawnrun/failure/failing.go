package failure

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type failing struct {
	store    ledgerport.Ledger
	live     table.Table[runnerexit.Exit]
	claimEnd func(runnerID string) (claim table.Claim[runnerexit.Exit], ok bool)
	losses   runnerdep.Losses
	touch    progress.Snapshots
}

func NewFailure(
	store ledgerport.Ledger,
	live table.Table[runnerexit.Exit],
	claimEnd func(runnerID string) (claim table.Claim[runnerexit.Exit], ok bool),
	losses runnerdep.Losses,
	touch progress.Snapshots,
) Failure {
	return &failing{store: store, live: live, claimEnd: claimEnd, losses: losses, touch: touch}
}

func (f *failing) Record(
	ctx context.Context,
	threadID string,
	runnerID string,
	spawnErr error,
) {
	if spawnErr == nil || errors.Is(spawnErr, supplier.ErrProviderExitedDuringStartup) {
		return
	}
	claim, _ := f.claimEnd(runnerID)
	f.live.Remove(runnerID)
	f.losses.LoseRefusedExit(ctx, runnerID, claim.Exit)
	if errors.Is(spawnErr, context.Canceled) {
		return
	}
	if _, live := f.live.ByThread(threadID); live {
		return
	}
	reason, detail := model.AgentExitSpawnFailed, Detail(spawnErr)
	refused := promptRefusal(spawnErr)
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
		return runner.Exit(st, exited, refused)
	})
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: record a failed spawn", "thread_id", threadID, "runner_id", runnerID, "err", err)
	}
	slog.WarnContext(ctx, "lifecycle: runner did not start",
		"component", "runner", "thread", threadID, "reason", reason, "err", spawnErr)
	f.touch.Touch(ctx, threadID)
}

func promptRefusal(
	spawnErr error,
) string {
	var neverStarted *flow.NotStarted
	if errors.As(spawnErr, &neverStarted) {
		return prompt.ReasonNotStarted
	}
	return prompt.ReasonDeliveryFailed
}
