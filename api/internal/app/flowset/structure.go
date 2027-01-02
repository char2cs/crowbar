package flowset

import (
	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/detached"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

func newStructure(
	in dependency.Inputs,
	finisher detached.Finisher,
) structure.Flows {
	repos := in.Repositories
	agents := in.Engines.Agents
	host := in.Engines.Extensions
	flows := structure.New(structure.Deps{
		Folders:   repos.Folder,
		Threads:   agents.ThreadReader,
		Editor:    agents.ThreadEditor,
		Relocator: agents.ThreadRelocator,
		Moves:     agents.DueMoves,
		View:      host.View,
		Registry:  host.Registry,
		Hook:      host.Hook,
		Action:    host.Action,
		Intents:   repos.Operation.Intents,
		Starter:   repos.Operation.Starter,
		Settler:   repos.Operation.Concluder,
		Spaces:    repos.Space.Reader,
		Records:   repos.Space.Remover,
		Owners:    submit.NewSpaceOwners(host.Space, host.Action, in.Registry.Declared),
		Bus:       in.Engines.Bus,
	})
	flows.Delete = detached.NewDeletes(flows.Delete, finisher)
	flows.Space = detached.NewSpaces(flows.Space, finisher)
	return flows
}
