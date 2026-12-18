package migrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

func NewDeps(ports Ports) migrate.Deps {
	return migrate.Deps{
		Handoff:   ports.Handoff,
		Store:     ports.Store,
		Threads:   threadView{threads: ports.Threads},
		Allocator: ports.Allocator,
		Keys:      ownerKeys(),
		Notices:   ports.Notices,
	}
}
