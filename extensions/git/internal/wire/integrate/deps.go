package integrate

import (
	lifecycle "github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/restore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/row"
)

func NewDeps(ports Ports) lifecycle.Deps {
	return lifecycle.Deps{
		Folders:    row.New(ports.Folders, ports.Lister, ports.Locks),
		Threads:    ports.Threads,
		Operations: operation.New(ports.Operations),
		Merging:    ports.Merging,
		Restorer:   restore.Restore{Git: ports.Git, Files: ports.Files},
		Strategies: ports.Strategies,
		Refresher:  row.Refresher{Listing: ports.Listing, Refresher: ports.Refresher},
		Git:        ports.Git,
		Logger:     ports.Logger,
	}
}
