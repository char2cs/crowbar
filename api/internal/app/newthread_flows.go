package app

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	extsubmit "github.com/char2cs/crowbar/api/internal/engine/extension/submit"
	extfooter "github.com/char2cs/crowbar/api/internal/engine/extension/submit/footer"
)

type newthreadFlows struct {
	flows       newthread.Flows
	provision   *provisionAsync
	reprovision *reprovisionAsync
}

func newNewthread(
	in Inputs,
	running *sync.WaitGroup,
) newthreadFlows {
	repos := in.Repositories
	host := in.Engines.Extensions
	flows := newthread.New(newthread.Deps{
		Reader:     in.Engines.Agents.ThreadReader,
		Editor:     in.Engines.Agents.ThreadEditor,
		Relocator:  in.Engines.Agents.ThreadRelocator,
		Starter:    repos.Operation.Starter,
		Settler:    repos.Operation.Settler,
		Operations: repos.Operation.Reader,
		Progress:   repos.Operation.Progressor,
		Intents:    repos.Operation.Intents,
		Folders:    repos.Folder,
		Footing:    in.Registry.Footing,
		Footers:    extfooter.NewFooters(host.Space, host.Dispatch),
		Submits:    extsubmit.NewSubmits(host.Space, host.Action),
		Retries:    extsubmit.NewRetries(host.Space, host.Action),
	})
	return newthreadFlows{
		flows:       flows,
		provision:   &provisionAsync{flow: flows.Provision, running: running},
		reprovision: &reprovisionAsync{flow: flows.Reprovision, running: running},
	}
}
