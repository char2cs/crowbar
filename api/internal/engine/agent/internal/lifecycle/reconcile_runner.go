package lifecycle

import (
	"context"
	"fmt"

	modelexit "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ReconcileRunner struct {
	store port.Ledger
	stale *StopStale
	dirs  RunnerDirs
	paths port.Paths
	home  string
}

func NewReconcileRunner(
	store port.Ledger,
	stale *StopStale,
	dirs RunnerDirs,
	paths port.Paths,
	home string,
) *ReconcileRunner {
	return &ReconcileRunner{store: store, stale: stale, dirs: dirs, paths: paths, home: home}
}

func (r *ReconcileRunner) Settle(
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
	return r.stale.Settle(ctx, threadID)
}

func (r *ReconcileRunner) exit(
	ctx context.Context,
	threadID string,
	runnerID string,
) error {
	_, _, err := r.store.Do(ctx, threadID, func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	) {
		if live, ok := st.LiveRunner(); !ok || live.RunnerID != runnerID {
			return nil, nil
		}
		exited := transcript.AliasLedgerRunnerExited{RunnerID: runnerID, Reason: modelexit.DaemonRestart}
		return transcript.LedgerExit(st, exited, transcript.LedgerReasonDaemonRestart)
	})
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile: thread %s: %w", threadID, err)
	}
	return nil
}
