package exit

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
)

type RunnerExitHandler interface {
	Reconcile(
		ctx context.Context,
		runnerID string,
	) string

	EndUnheld(
		ctx context.Context,
		runnerID string,
	)
	OnExit(
		home string,
		runnerID string,
		tmpDir string,
		watch runlive.ResumeWatch,
	) func(code int, screen string)
}

type runnerExitHandler struct {
	reconcile Reconcile
	live      table.Table[runlive.RunnerExit]
	locks     ledgerlock.Locker
	dirs      runnerdep.Dirs
	conns     registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func NewRunnerExitHandler(
	reconcile Reconcile,
	live table.Table[runlive.RunnerExit],
	locks ledgerlock.Locker,
	dirs runnerdep.Dirs,
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
) RunnerExitHandler {
	return &runnerExitHandler{reconcile: reconcile, live: live, locks: locks, dirs: dirs, conns: conns}
}

func (h *runnerExitHandler) Reconcile(
	ctx context.Context,
	runnerID string,
) string {
	return h.reconcile.Reconcile(ctx, runnerID)
}

func (h *runnerExitHandler) EndUnheld(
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

func (h *runnerExitHandler) OnExit(
	home string,
	runnerID string,
	tmpDir string,
	watch runlive.ResumeWatch,
) func(code int, screen string) {
	return func(
		code int,
		screen string,
	) {
		ctx := context.Background()
		h.dirs.Reap(ctx, home, tmpDir)
		h.conns.Drop(runnerID)
		h.live.NoteExit(runnerID, runlive.RunnerExit{Code: code, Screen: screen, Resume: watch})
		if h.live.ExitBeforeStart(runnerID) {
			return
		}
		h.EndUnheld(ctx, runnerID)
	}
}
