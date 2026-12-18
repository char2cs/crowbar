package lifecycle

import (
	"cmp"
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ExitReconcile struct {
	forget  *ExitForget
	live    *RunnerLive
	store   port.Ledger
	losses  *ResumeLosses
	retirer RunnerTurnRetirer
	touch   phase.Snapshots
}

func NewExitReconcile(
	forget *ExitForget,
	live *RunnerLive,
	store port.Ledger,
	losses *ResumeLosses,
	retirer RunnerTurnRetirer,
	touch phase.Snapshots,
) *ExitReconcile {
	return &ExitReconcile{forget: forget, live: live, store: store, losses: losses, retirer: retirer, touch: touch}
}

func (r *ExitReconcile) Reconcile(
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
	reason := cmp.Or(claim.Cause, lost, exit.Exited)
	r.record(ctx, threadID, transcript.AliasLedgerRunnerExited{
		RunnerID: runnerID, Reason: reason, ExitCode: claim.Exit.Code,
	})
	r.retirer.Retire(threadID, runnerID)
	slog.InfoContext(ctx, "lifecycle: runner ended", "component", "runner", "thread", threadID, "reason", reason)
	return reason
}

func (r *ExitReconcile) claim(
	runnerID string,
) (
	claim table.Claim[RunnerExit],
	ok bool,
) {
	runner, ok := r.live.ByRunner(runnerID)
	if !ok {
		return table.Claim[RunnerExit]{}, false
	}
	r.live.InTurnOrder(runner.CurrentChatID, func() {
		claim, ok = r.live.ClaimExit(runnerID)
	})
	return claim, ok
}

func (r *ExitReconcile) record(
	ctx context.Context,
	threadID string,
	exited transcript.AliasLedgerRunnerExited,
) {
	_, _, err := r.store.Do(ctx, threadID, func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	) {
		salvaged, err := r.retirer.ExitRows(st, threadID, exited.RunnerID)
		if err != nil {
			return nil, err
		}
		ended, err := transcript.LedgerExit(st, exited, transcript.LedgerReasonRunnerExited)
		return append(salvaged, ended...), err
	})
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: record runner exit",
			"thread_id", threadID, "runner_id", exited.RunnerID, "err", err)
	}
}
