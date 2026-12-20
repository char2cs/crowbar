package integrate

import (
	domainintegrate "github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/restore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/row"
)

func NewDeps(ports Ports) domainintegrate.Deps {
	return domainintegrate.Deps{
		Folders:    row.folderView{Folders: ports.Folders, Lister: ports.Lister, Checker: ports.Locks},
		Threads:    ports.Threads,
		Operations: operation.starter{Operations: ports.Operations},
		Merging:    ports.Merging,
		Restorer:   restore.Restore{Git: ports.Git, Files: ports.Files},
		Strategies: ports.Strategies,
		Refresher:  row.Refresher{Listing: ports.Listing, Refresher: ports.Refresher},
		Git:        ports.Git,
		Logger:     ports.Logger,
	}
}
