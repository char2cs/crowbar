package reconcile

import (
	"context"
	"fmt"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type bootRunner struct {
	store       port.Ledger
	settleStale func(ctx context.Context, threadID string) error
	dirs        runnerdep.Dirs
	paths       port.Paths
	home        string
}

func NewRunner(
	store port.Ledger,
	settleStale func(ctx context.Context, threadID string) error,
	dirs runnerdep.Dirs,
	paths port.Paths,
	home string,
) Runner {
	return &bootRunner{store: store, settleStale: settleStale, dirs: dirs, paths: paths, home: home}
}

func (r *bootRunner) Settle(
	ctx context.Context,
	threadID string,
) error {
	st, err := r.store.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile: thread %s: %w", threadID, err)
	}
	dead, ok := st.LiveRunner()
	if ok {
		r.dirs.Reap(ctx, r.home, r.paths.RunnerDir(r.home, threadID, dead.RunnerID, dead.Provider))
		if err = r.exit(ctx, threadID, dead.RunnerID); err != nil {
			return err
		}
	}
	return r.settleStale(ctx, threadID)
}

func (r *bootRunner) exit(
	ctx context.Context,
	threadID string,
	runnerID string,
) error {
	_, _, err := r.store.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		if live, ok := st.LiveRunner(); !ok || live.RunnerID != runnerID {
			return nil, nil
		}
		exited := modelrunner.Exited{RunnerID: runnerID, Reason: model.AgentExitDaemonRestart}
		return modelrunner.Exit(st, exited, prompt.ReasonDaemonRestart)
	})
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile: thread %s: %w", threadID, err)
	}
	return nil
}
