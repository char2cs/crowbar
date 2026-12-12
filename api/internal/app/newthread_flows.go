package app

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type newthreadFlows struct {
	create *newthread.Newthread
	start  *newthread.Start
	retry  *newthread.Retry
	fail   *newthread.Fail
}

func newNewthread(
	in Inputs,
	slots *extension.SlotCaller,
) newthreadFlows {
	repos := in.Repositories
	threads := in.Engines.Agents.Threads()
	registry := in.Registry
	fail := newthread.NewFail(threads, repos.OperationSettle)
	start := newthread.NewStart(repos.Folder, repos.OperationReader, repos.OperationStep, repos.OperationSettle, threads, fail)
	pull := newthread.NewPull(extension.NewFooters(slots))
	place := newthread.NewPlace(repos.Folder, threads)
	driver := newthread.NewRetryDriver(repos.Intents, repos.OperationStep, repos.Folder, extension.NewRetries(in.Engines.Extensions), pull, place)
	return newthreadFlows{
		create: newthread.New(threads, repos.OperationStart, repos.Intents, repos.OperationSettle, repos.Folder, registry),
		start:  start,
		retry:  newthread.NewRetry(repos.OperationReader, repos.Intents, threads, driver, start, fail),
		fail:   fail,
	}
}
