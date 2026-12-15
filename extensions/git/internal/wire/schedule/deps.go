package schedule

import "github.com/char2cs/crowbar/extensions/git/internal/schedule"

func NewDeps(ports Ports) schedule.Deps {
	branches := lookup{lister: ports.Lister}
	return schedule.Deps{
		Folders:     folderView{folders: ports.Folders, branches: branches, checker: ports.Locks},
		Threads:     threadView{threads: ports.Threads, folders: ports.Folders},
		Forge:       ports.Forge,
		Git:         git{runner: ports.Runner},
		Chips:       chips{folders: ports.Folders, threads: ports.Threads, branches: branches, statuses: ports.Statuses, forge: ports.Forge, decorating: ports.Decorating},
		Decorations: ports.Decorations,
		Marked:      ports.Marked,
		Storage:     ports.Storage,
		Logger:      ports.Logger,
	}
}
