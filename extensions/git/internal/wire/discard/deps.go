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
		Folders:    row.New(ports.Folders, wirefolder.NewLocks(ports.Locks), ports.Worktrees, ports.Logger),
		Threads:    thread.New(ports.Threads),
		Worktrees:  ports.Checkouts,
		Ownership:  row.Ownership{Roots: ports.Roots},
		Risks:      risk.Adapter{Merge: ports.Merge},
		Repos:      risk.New(ports.Defaults),
		Operations: operation.New(ports.Operations),
		Git:        ports.Git,
		Logger:     ports.Logger,
	}
}
