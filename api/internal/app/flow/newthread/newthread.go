package newthread

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/failure"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/launch"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/placement"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/provisioning"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/reprovisioning"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/roster"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/submission"
)

func New(
	deps Deps,
) Flows {
	fail := failure.New(deps.Editor, deps.Settler, deps.Folders, deps.Progress, deps.Intents)
	start := launch.New(deps.Folders, deps.Operations, deps.Progress, deps.Settler, deps.Editor, fail, deps.Intents)
	pull := retrieval.New(deps.Footers)
	place := placement.New(deps.Folders, deps.Relocator)
	lookup := roster.New(deps.Folders, deps.Footing)
	submit := submission.New(deps.Submits, pull, place, deps.Intents, deps.Progress, deps.Intents)
	driver := retrial.NewDriver(deps.Intents, deps.Progress, deps.Folders, deps.Retries, pull, place, deps.Intents)
	retrier := retrial.New(deps.Operations, deps.Intents, deps.Reader, deps.Editor, driver, start, fail, deps.Settler)
	return Flows{
		Create:      creation.New(deps.Reader, deps.Editor, deps.Starter, deps.Settler, deps.Folders, deps.Footing, fail, deps.Intents),
		Start:       start,
		Fail:        fail,
		Provision:   provisioning.New(lookup, submit, start, fail),
		Reprovision: reprovisioning.New(deps.Operations, lookup, retrier, deps.Folders),
	}
}
