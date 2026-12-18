package exit

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/hookdep"
)

type RunnerExitHandler struct {
	reconcile *Reconcile
	Live      *live.RunnerLive
	locks     hookdep.Locker
	Dirs      runner.Dirs
	Conns     *live.RunnerConns
}

func NewRunnerExitHandler(
	reconcile *Reconcile,
	live *live.RunnerLive,
	locks hookdep.Locker,
	dirs runner.Dirs,
	conns *live.RunnerConns,
) *RunnerExitHandler {
	return &RunnerExitHandler{reconcile: reconcile, Live: live, locks: locks, Dirs: dirs, Conns: conns}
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
	runner, ok := h.Live.ByRunner(runnerID)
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
	watch live.ResumeWatch,
) func(code int, screen string) {
	return func(
		code int,
		screen string,
	) {
		ctx := context.Background()
		h.Dirs.Reap(ctx, home, tmpDir)
		h.Conns.Drop(runnerID)
		h.Live.NoteExit(runnerID, live.RunnerExit{Code: code, Screen: screen, Resume: watch})
		if h.Live.ExitBeforeStart(runnerID) {
			return
		}
		h.EndUnheld(ctx, runnerID)
	}
}
