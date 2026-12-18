package reconcile

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Runner struct {
	Store port.Ledger
	stale *halt.StopStale
	Dirs  runner.Dirs
	paths port.Paths
	home  string
}

func NewRunner(
	store port.Ledger,
	stale *halt.StopStale,
	dirs runner.Dirs,
	paths port.Paths,
	home string,
) *Runner {
	return &Runner{Store: store, stale: stale, Dirs: dirs, paths: paths, home: home}
}

func (r *Runner) Settle(
	ctx context.Context,
	threadID string,
) error {
	st, err := r.Store.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile: thread %s: %w", threadID, err)
	}
	dead, ok := st.LiveRunner()
	if ok {
		r.Dirs.Reap(ctx, r.home, r.paths.RunnerDir(r.home, threadID, dead.RunnerID, dead.Provider))
		if err = r.exit(ctx, threadID, dead.RunnerID); err != nil {
			return err
		}
	}
	return r.stale.Settle(ctx, threadID)
}

func (r *Runner) exit(
	ctx context.Context,
	threadID string,
	runnerID string,
) error {
	_, _, err := r.Store.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		if live, ok := st.LiveRunner(); !ok || live.RunnerID != runnerID {
			return nil, nil
		}
		exited := ledger.RunnerExited{RunnerID: runnerID, Reason: model.AgentExitDaemonRestart}
		return ledger.Exit(st, exited, ledger.ReasonDaemonRestart)
	})
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile: thread %s: %w", threadID, err)
	}
	return nil
}
