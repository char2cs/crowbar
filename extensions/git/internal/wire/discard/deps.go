package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/thread"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

func NewDeps(ports Ports) discard.Deps {
	return discard.Deps{
		Folders:    row.FolderView{Index: ports.Folders, Locks: wirefolder.NewLocks(ports.Locks), Lister: ports.Worktrees, Logger: ports.Logger},
		Threads:    thread.ThreadView{Source: ports.Threads},
		Worktrees:  ports.Checkouts,
		Ownership:  row.Ownership{Roots: ports.Roots},
		Risks:      risk.Risks{Merge: ports.Merge},
		Repos:      risk.Repos{Defaults: ports.Defaults},
		Operations: operation.OperationStarter{Source: ports.Operations},
		Git:        ports.Git,
		Logger:     ports.Logger,
	}
}
