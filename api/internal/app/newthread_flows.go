package app

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	extsubmit "github.com/char2cs/crowbar/api/internal/engine/extension/submit"
	extfooter "github.com/char2cs/crowbar/api/internal/engine/extension/submit/footer"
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
	running *sync.WaitGroup,
) newthreadFlows {
	repos := in.Repositories
	reader, editor, relocator := in.Engines.Agents.ThreadReader, in.Engines.Agents.ThreadEditor, in.Engines.Agents.ThreadRelocator
	registry := in.Registry
	host := in.Engines.Extensions
	fail := newthread.NewFail(editor, repos.Operation.Settler)
	start := newthread.NewStart(repos.Folder, repos.Operation.Reader, repos.Operation.Progressor, repos.Operation.Settler, editor, fail)
	pull := newthread.NewPull(extfooter.NewFooters(host.Space, host.Dispatch))
	place := newthread.NewPlace(repos.Folder, relocator)
	roster := newthread.NewRoster(repos.Folder, registry.Footing)
	submit := newthread.NewSubmit(extsubmit.NewSubmits(host.Space, host.Action), pull, place, repos.Operation.Intents, repos.Operation.Progressor, editor)
	driver := newthread.NewRetryDriver(repos.Operation.Intents, repos.Operation.Progressor, repos.Folder, extsubmit.NewRetries(host.Space, host.Action), pull, place)
	retry := newthread.NewRetry(repos.Operation.Reader, repos.Operation.Intents, reader, editor, driver, start, fail)
	return newthreadFlows{
		create:      newthread.New(reader, editor, repos.Operation.Starter, repos.Operation.Settler, repos.Folder, registry.Footing, fail),
		start:       start,
		fail:        fail,
		provision:   &provisionAsync{flow: newthread.NewProvision(roster, submit, start, fail), running: running},
		reprovision: &reprovisionAsync{flow: newthread.NewReprovision(repos.Operation.Reader, roster, retry), running: running},
	}
}
