package process

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (r *Runner) Drain(
	ctx context.Context,
	scope StopScope,
) {
	procs := r.covered(scope)
	finished := make(chan struct{})
	go func() {
		for _, proc := range procs {
			<-proc.exited
		}
		close(finished)
	}()
	timer := time.NewTimer(r.limits.DrainWait)
	defer timer.Stop()
	select {
	case <-finished:
		return
	case <-timer.C:
	case <-ctx.Done():
	}
	for _, proc := range procs {
		proc.cancel(model.ErrCancelled)
	}
	<-finished
}

func (r *Runner) track(
	proc *Process,
) {
	r.liveMu.Lock()
	defer r.liveMu.Unlock()
	r.live[proc] = struct{}{}
}

func (r *Runner) untrack(
	proc *Process,
) {
	r.liveMu.Lock()
	defer r.liveMu.Unlock()
	delete(r.live, proc)
}

func (r *Runner) covered(
	scope StopScope,
) (
	procs []*Process,
) {
	r.liveMu.Lock()
	defer r.liveMu.Unlock()
	procs = slices.Collect(maps.Keys(r.live))
	return slices.DeleteFunc(procs, func(proc *Process) bool { return !scope.covers(proc.spec) })
}
