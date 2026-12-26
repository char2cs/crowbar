package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	port "github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/chip"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/thread"
)

func NewDeps(ports Ports) port.Deps {
	branches := row.Lookup{Lister: ports.Lister}
	threads := thread.New(ports.Threads, ports.Folders)
	return port.Deps{
		Folders:     row.New(ports.Folders, branches, ports.Locks),
		Threads:     threads,
		Forge:       ports.Forge,
		Git:         remote.Git{Runner: ports.Runner},
		Chips:       newChips(ports, branches, threads),
		Decorations: ports.Decorations,
		Marked:      ports.Marked,
		Protector:   protector{locks: ports.Locks, folders: ports.Folders, rows: ports.Rows},
		Storage:     ports.Storage,
		Logger:      ports.Logger,
	}
}

func newChips(
	ports Ports,
	branches row.Lookup,
	threads chat.Threads,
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
