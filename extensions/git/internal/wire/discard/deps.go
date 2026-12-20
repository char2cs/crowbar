package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/row"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

func NewDeps(ports Ports) discard.Deps {
	return discard.Deps{
		Folders:    row.folderView{Index: ports.Folders, Locks: wirefolder.NewLocks(ports.Locks), Lister: ports.Worktrees, Logger: ports.Logger},
		Threads:    thread.threadView{Source: ports.Threads},
		Worktrees:  ports.Checkouts,
		Ownership:  row.Ownership{Roots: ports.Roots},
		Risks:      risk.Adapter{Merge: ports.Merge},
		Repos:      risk.repos{Defaults: ports.Defaults},
		Operations: operation.starter{Source: ports.Operations},
		Git:        ports.Git,
		Logger:     ports.Logger,
	}
}
