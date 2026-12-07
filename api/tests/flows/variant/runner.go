package variant

import (
	"context"
	"sync"
)

type Runner struct {
	workers int
	exec    Executor
}

func NewRunner(
	workers int,
	exec Executor,
) Runner {
	return Runner{workers: max(workers, 1), exec: exec}
}

func (r Runner) Run(
	ctx context.Context,
	jobs []Job,
) (
	outcomes []Outcome,
) {
	outcomes = make([]Outcome, len(jobs))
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
	jobs []Job,
	outcomes []Outcome,
	queue <-chan int,
) {
	for index := range queue {
		outcomes[index] = outcomeOf(jobs[index], r.exec.Execute(ctx, jobs[index]))
	}
}
