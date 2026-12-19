package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

func NewDeps(ports Ports) integrate.Deps {
	return integrate.Deps{
		Folders:    folderView{folders: ports.Folders, lister: ports.Lister, checker: ports.Locks},
		Threads:    ports.Threads,
		Operations: starter{operations: ports.Operations},
		Merging:    ports.Merging,
		Restorer:   restorer{git: ports.Git, files: ports.Files},
		Strategies: ports.Strategies,
		Refresher:  refresher{listing: ports.Listing, refresher: ports.Refresher},
		Git:        ports.Git,
		Logger:     ports.Logger,
	}
}
