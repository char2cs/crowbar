package schedule

import (
	port "github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/chip"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
)

func NewDeps(ports Ports) port.Deps {
	branches := row.Lookup{Lister: ports.Lister}
	threads := thread.threadView{Threads: ports.Threads, Folders: ports.Folders}
	return port.Deps{
		Folders:     row.folderView{Folders: ports.Folders, Branches: branches, Checker: ports.Locks},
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
	threads thread.threadView,
) chip.Adapter {
	return chip.Adapter{
		Folders:    ports.Folders,
		Threads:    threads,
		Branches:   branches,
		Statuses:   ports.Statuses,
		Forge:      ports.Forge,
		Decorating: ports.Decorating,
	}
}
