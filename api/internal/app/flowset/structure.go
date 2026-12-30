package flowset

import (
	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/rowwork"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

func newStructure(
	in dependency.Inputs,
	work rowwork.Source,
) structure.Flows {
	repos := in.Repositories
	agents := in.Engines.Agents
	host := in.Engines.Extensions
	return structure.New(structure.Deps{
		Folders:   repos.Folder,
		Threads:   agents.ThreadReader,
		Editor:    agents.ThreadEditor,
		Work:      work,
		Paths:     in.Files,
		Relocator: agents.ThreadRelocator,
		Moves:     agents.DueMoves,
		View:      host.View,
		Registry:  host.Registry,
		Hook:      host.Hook,
		Action:    host.Action,
		Intents:   repos.Operation.Intents,
		Starter:   repos.Operation.Starter,
		Settler:   repos.Operation.Settler,
		Spaces:    repos.Space.Reader,
		Records:   repos.Space.Remover,
		Owners:    submit.NewSpaceOwners(host.Space, host.Action, in.Registry.Declared),
		Bus:       in.Engines.Bus,
	})
}
