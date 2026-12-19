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
	threads := agents.Threads()
	host := in.Engines.Extensions
	flows.read = structure.New(repos.Folder, threads, host, repos.Intents)
	flows.creator = structure.NewCreator(repos.Folder, host)
	flows.deleter = structure.NewDelete(repos.Folder, threads)
	flows.renamer = structure.NewRenamer(repos.Folder, host)
	flows.space = structure.NewSpace(repos.OperationStart, repos.OperationSettle, repos.Intents, repos.Folder, threads,
		submit.NewSpaceOwners(host, in.Registry), repos.SpaceRemover)
	flows.mover = structure.NewMover(repos.Folder, repos.Folder, threads, repos.SpaceReader, host, threads)
	flows.folderRe = structure.NewFolderRetry(host)
	flows.due = structure.NewDue(in.Engines.Bus, agents.DueMoves(), threads, host, repos.Folder, repos.SpaceReader)
	return flows
}
