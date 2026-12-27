package schedule

import (
	port "github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/thread"
)

func NewDeps(ports Ports) port.Deps {
	return port.Deps{
		Folders:     row.New(ports.Folders, row.Lookup{Lister: ports.Lister}, ports.Locks),
		Threads:     thread.New(ports.Threads, ports.Folders),
		Forge:       ports.Forge,
		Pulls:       ports.Pulls,
		Git:         remote.Git{Runner: ports.Runner},
		Decorations: ports.Decorations,
		Marked:      ports.Marked,
		Protector:   protector{locks: ports.Locks},
		Storage:     ports.Storage,
		Errands:     ports.Errands,
		Logger:      ports.Logger,
	}
}
