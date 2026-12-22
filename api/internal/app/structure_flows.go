package app

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

type structureFlows struct {
	read     *structure.Structure
	creator  *structure.Creator
	deleter  *structure.Delete
	renamer  *structure.Renamer
	space    *structure.Space
	due      *structure.Due
	mover    *structure.Mover
	folderRe *structure.FolderRetry
}

func newStructure(
	in Inputs,
) (
	flows structureFlows,
) {
	repos := in.Repositories
	agents := in.Engines.Agents
	reader, editor, relocator := agents.ThreadReader, agents.ThreadEditor, agents.ThreadRelocator
	host := in.Engines.Extensions
	flows.read = structure.New(repos.Folder, reader, host.View, host.Registry, repos.Operation.Intents)
	flows.creator = structure.NewCreator(repos.Folder, host.Registry)
	flows.deleter = structure.NewDelete(repos.Folder, reader, editor)
	flows.renamer = structure.NewRenamer(repos.Folder, host.Hook, host.Registry, host.Action)
	flows.space = structure.NewSpace(repos.Operation.Starter, repos.Operation.Settler, repos.Operation.Intents, repos.Folder, reader, editor,
		submit.NewSpaceOwners(host.Space, host.Action, in.Registry.Declared), repos.Space.Remover)
	flows.mover = structure.NewMover(repos.Folder, repos.Folder, relocator, reader, repos.Space.Reader, host.View, host.Registry, host.Action, reader)
	flows.folderRe = structure.NewFolderRetry(host.Hook, host.Action)
	flows.due = structure.NewDue(in.Engines.Bus, agents.DueMoves, relocator, host.Action, repos.Folder, repos.Space.Reader)
	return flows
}
