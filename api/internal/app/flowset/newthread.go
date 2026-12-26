package flowset

import (
	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/provisioning"
	extsubmit "github.com/char2cs/crowbar/api/internal/engine/extension/submit"
	extfooter "github.com/char2cs/crowbar/api/internal/engine/extension/submit/footer"
)

type Newthread struct {
	Flows       newthread.Flows
	Provision   provisioning.Provision
	Reprovision provisioning.Reprovision
}

func newNewthread(
	in dependency.Inputs,
	background *provisioning.Background,
) Newthread {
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
	return Newthread{
		Flows:       flows,
		Provision:   provisioning.NewProvision(flows.Provision, background),
		Reprovision: provisioning.NewReprovision(flows.Reprovision, background),
	}
}
