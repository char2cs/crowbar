package lifecycle

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/hookdep"
)

type RunnerExitHandler struct {
	reconcile *ExitReconcile
	live      *RunnerLive
	locks     hookdep.Locker
	dirs      RunnerDirs
	conns     *RunnerConns
}

func NewRunnerExitHandler(
	reconcile *ExitReconcile,
	live *RunnerLive,
	locks hookdep.Locker,
	dirs RunnerDirs,
	conns *RunnerConns,
) *RunnerExitHandler {
	return &RunnerExitHandler{reconcile: reconcile, live: live, locks: locks, dirs: dirs, conns: conns}
}

func (h *RunnerExitHandler) Reconcile(
	ctx context.Context,
	runnerID string,
) string {
	return h.reconcile.Reconcile(ctx, runnerID)
}

func (h *RunnerExitHandler) EndUnheld(
	ctx context.Context,
	runnerID string,
) {
	ctx = context.WithoutCancel(ctx)
	runner, ok := h.live.ByRunner(runnerID)
	if !ok {
		h.reconcile.Reconcile(ctx, runnerID)
		return
	}
	unlock, err := h.locks.Lock(ctx, runner.CurrentChatID)
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: record runner exit: hold the thread", "runner_id", runnerID, "err", err)
		return
	}
	defer unlock()
	h.reconcile.Reconcile(ctx, runnerID)
}

func (h *RunnerExitHandler) OnExit(
	home string,
	runnerID string,
	tmpDir string,
	watch ResumeWatch,
) func(code int, screen string) {
	return func(
		code int,
		screen string,
	) {
		ctx := context.Background()
		h.dirs.Reap(ctx, home, tmpDir)
		h.conns.Drop(runnerID)
		h.live.NoteExit(runnerID, RunnerExit{Code: code, Screen: screen, Resume: watch})
		if h.live.ExitBeforeStart(runnerID) {
			return
		}
		h.EndUnheld(ctx, runnerID)
	}
}
