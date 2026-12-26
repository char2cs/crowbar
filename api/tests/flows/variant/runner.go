package variant

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type Runner struct {
	workers int
	exec    verdict.Executor
}

func NewRunner(
	workers int,
	exec verdict.Executor,
) Runner {
	return Runner{workers: max(workers, 1), exec: exec}
}

func (r Runner) Run(
	ctx context.Context,
	jobs []verdict.Job,
) (
	outcomes []verdict.Outcome,
) {
	outcomes = make([]verdict.Outcome, len(jobs))
	queue := make(chan int)
	var group sync.WaitGroup
	for range min(r.workers, len(jobs)) {
		group.Go(func() { r.work(ctx, jobs, outcomes, queue) })
	}
	for index := range jobs {
		queue <- index
	}
	close(queue)
	group.Wait()
	return outcomes
}

func (r Runner) work(
	ctx context.Context,
	jobs []verdict.Job,
	outcomes []verdict.Outcome,
	queue <-chan int,
) {
	for index := range queue {
		outcomes[index] = verdict.OutcomeOf(jobs[index], r.exec.Execute(ctx, jobs[index]))
	}
}
