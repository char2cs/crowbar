package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

func NewDeps(ports Ports) discard.Deps {
	return discard.Deps{
		Folders:    folderView{index: ports.Folders, locks: wirefolder.NewLocks(ports.Locks), lister: ports.Worktrees, logger: ports.Logger},
		Threads:    threadView{source: ports.Threads},
		Worktrees:  ports.Checkouts,
		Ownership:  ownership{roots: ports.Roots},
		Risks:      risks{merge: ports.Merge},
		Repos:      repos{defaults: ports.Defaults},
		Operations: operationStarter{source: ports.Operations},
		Git:        ports.Git,
		Logger:     ports.Logger,
	}
}
