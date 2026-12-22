package exit

import (
	"cmp"
	"context"
	"log/slog"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type finalizing struct {
	forget  Forget
	live    table.Table[runnerexit.Exit]
	store   ledgerport.Ledger
	losses  runnerdep.Losses
	retirer runnerdep.TurnRetirer
	touch   progress.Snapshots
}

func NewFinalization(
	forget Forget,
	live table.Table[runnerexit.Exit],
	store ledgerport.Ledger,
	losses runnerdep.Losses,
	retirer runnerdep.TurnRetirer,
	touch progress.Snapshots,
) Finalization {
	return &finalizing{forget: forget, live: live, store: store, losses: losses, retirer: retirer, touch: touch}
}

func (r *finalizing) Finalize(
	ctx context.Context,
	runnerID string,
) string {
	ctx = context.WithoutCancel(ctx)
	r.forget.Forget(runnerID)
	claim, ok := r.claim(runnerID)
	if !ok {
		return ""
	}
	defer r.live.Remove(runnerID)
	if !claim.Started {
		return ""
	}
	threadID := claim.Runner.CurrentChatID
	defer r.touch.Touch(ctx, threadID)
	lost := r.losses.LoseRefusedExit(ctx, runnerID, claim.Exit)
	reason := cmp.Or(claim.Cause, lost, model.AgentExitExited)
	r.record(ctx, threadID, modelrunner.Exited{
		RunnerID: runnerID, Reason: reason, ExitCode: claim.Exit.Code,
	})
	r.retirer.Retire(threadID, runnerID)
	slog.InfoContext(ctx, "lifecycle: runner ended", "component", "runner", "thread", threadID, "reason", reason)
	return reason
}

func (r *finalizing) claim(
	runnerID string,
) (
	claim table.Claim[runnerexit.Exit],
	ok bool,
) {
	runner, ok := r.live.ByRunner(runnerID)
	if !ok {
		return table.Claim[runnerexit.Exit]{}, false
	}
	r.live.InTurnOrder(runner.CurrentChatID, func() {
		claim, ok = r.live.ClaimExit(runnerID)
	})
	return claim, ok
}

func (r *finalizing) record(
	ctx context.Context,
	threadID string,
	exited modelrunner.Exited,
) {
	_, _, err := r.store.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		salvaged, err := r.retirer.ExitRows(st, threadID, exited.RunnerID)
		if err != nil {
			return nil, err
		}
		ended, err := modelrunner.Exit(st, exited, prompt.ReasonRunnerExited)
		return append(salvaged, ended...), err
	})
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: record runner exit",
			"thread_id", threadID, "runner_id", exited.RunnerID, "err", err)
	}
}
