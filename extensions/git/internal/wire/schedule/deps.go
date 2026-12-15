package schedule

import "github.com/char2cs/crowbar/extensions/git/internal/schedule"

func NewDeps(ports Ports) schedule.Deps {
	branches := lookup{lister: ports.Lister}
	threads := threadView{threads: ports.Threads, folders: ports.Folders}
	return schedule.Deps{
		Folders:     folderView{folders: ports.Folders, branches: branches, checker: ports.Locks},
		Threads:     threads,
		Forge:       ports.Forge,
		Git:         git{runner: ports.Runner},
		Chips:       newChips(ports, branches, threads),
		Decorations: ports.Decorations,
		Marked:      ports.Marked,
		Storage:     ports.Storage,
		Logger:      ports.Logger,
	}
}

func newChips(
	ports Ports,
	branches lookup,
	threads threadView,
) chips {
	return chips{
		folders:    ports.Folders,
		threads:    threads,
		branches:   branches,
		statuses:   ports.Statuses,
		forge:      ports.Forge,
		decorating: ports.Decorating,
	}
}
