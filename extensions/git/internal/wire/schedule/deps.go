package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/chip"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/thread"
)

func NewDeps(ports Ports) schedule.Deps {
	branches := row.Lookup{Lister: ports.Lister}
	threads := thread.ThreadView{Threads: ports.Threads, Folders: ports.Folders}
	return schedule.Deps{
		Folders:     row.FolderView{Folders: ports.Folders, Branches: branches, Checker: ports.Locks},
		Threads:     threads,
		Forge:       ports.Forge,
		Git:         remote.Git{Runner: ports.Runner},
		Chips:       newChips(ports, branches, threads),
		Decorations: ports.Decorations,
		Marked:      ports.Marked,
		Storage:     ports.Storage,
		Logger:      ports.Logger,
	}
}

func newChips(
	ports Ports,
	branches row.Lookup,
	threads thread.ThreadView,
) chip.Chips {
	return chip.Chips{
		Folders:    ports.Folders,
		Threads:    threads,
		Branches:   branches,
		Statuses:   ports.Statuses,
		Forge:      ports.Forge,
		Decorating: ports.Decorating,
	}
}
