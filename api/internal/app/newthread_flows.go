package app

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type newthreadFlows struct {
	create      *newthread.Newthread
	start       *newthread.Start
	fail        *newthread.Fail
	provision   *provisionAsync
	reprovision *reprovisionAsync
}

func newNewthread(
	in Inputs,
	slots *extension.SlotCaller,
	running *sync.WaitGroup,
) newthreadFlows {
	repos := in.Repositories
	threads := in.Engines.Agents.Threads()
	registry := in.Registry
	host := in.Engines.Extensions
	fail := newthread.NewFail(threads, repos.OperationSettle)
	start := newthread.NewStart(repos.Folder, repos.OperationReader, repos.OperationStep, repos.OperationSettle, threads, fail)
	pull := newthread.NewPull(extension.NewFooters(slots))
	place := newthread.NewPlace(repos.Folder, threads)
	roster := newthread.NewRoster(repos.Folder, registry)
	submit := newthread.NewSubmit(extension.NewSubmits(host), pull, place, repos.Intents, repos.OperationStep, threads)
	driver := newthread.NewRetryDriver(repos.Intents, repos.OperationStep, repos.Folder, extension.NewRetries(host), pull, place)
	retry := newthread.NewRetry(repos.OperationReader, repos.Intents, threads, driver, start, fail)
	return newthreadFlows{
		create:      newthread.New(threads, repos.OperationStart, repos.Intents, repos.OperationSettle, repos.Folder, registry),
		start:       start,
		fail:        fail,
		provision:   &provisionAsync{flow: newthread.NewProvision(roster, submit, start, fail), running: running},
		reprovision: &reprovisionAsync{flow: newthread.NewReprovision(repos.OperationReader, roster, retry), running: running},
	}
}
