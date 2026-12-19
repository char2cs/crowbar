package exit

import (
	"cmp"
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Reconcile interface {
	Reconcile(
		ctx context.Context,
		runnerID string,
	) string
}

type reconcile struct {
	forget  Forget
	live    *live.RunnerLive
	store   port.Ledger
	losses  resume.Losses
	retirer runner.TurnRetirer
	touch   thread.LiveSnapshots
}

func NewReconcile(
	forget Forget,
	live *live.RunnerLive,
	store port.Ledger,
	losses resume.Losses,
	retirer runner.TurnRetirer,
	touch thread.LiveSnapshots,
) Reconcile {
	return &reconcile{forget: forget, live: live, store: store, losses: losses, retirer: retirer, touch: touch}
}

func (r *reconcile) Reconcile(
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
	r.record(ctx, threadID, ledger.RunnerExited{
		RunnerID: runnerID, Reason: reason, ExitCode: claim.Exit.Code,
	})
	r.retirer.Retire(threadID, runnerID)
	slog.InfoContext(ctx, "lifecycle: runner ended", "component", "runner", "thread", threadID, "reason", reason)
	return reason
}

func (r *reconcile) claim(
	runnerID string,
) (
	claim thread.LiveClaim[live.RunnerExit],
	ok bool,
) {
	runner, ok := r.live.ByRunner(runnerID)
	if !ok {
		return thread.LiveClaim[live.RunnerExit]{}, false
	}
	r.live.InTurnOrder(runner.CurrentChatID, func() {
		claim, ok = r.live.ClaimExit(runnerID)
	})
	return claim, ok
}

func (r *reconcile) record(
	ctx context.Context,
	threadID string,
	exited ledger.RunnerExited,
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
		ended, err := ledger.Exit(st, exited, ledger.ReasonRunnerExited)
		return append(salvaged, ended...), err
	})
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: record runner exit",
			"thread_id", threadID, "runner_id", exited.RunnerID, "err", err)
	}
}
