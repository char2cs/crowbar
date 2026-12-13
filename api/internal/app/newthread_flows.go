package app

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type newthreadFlows struct {
	create *newthread.Newthread
	start  *newthread.Start
	fail   *newthread.Fail
}

func newNewthread(
	in Inputs,
) newthreadFlows {
	repos := in.Repositories
	threads := in.Engines.Agents.Threads()
	registry := in.Registry
	fail := newthread.NewFail(threads, repos.OperationSettle)
	start := newthread.NewStart(repos.Folder, repos.OperationReader, repos.OperationStep, repos.OperationSettle, threads, fail)
	return newthreadFlows{
		create: newthread.New(threads, repos.OperationStart, repos.Intents, repos.OperationSettle, repos.Folder, registry),
		start:  start,
		fail:   fail,
	}
}
