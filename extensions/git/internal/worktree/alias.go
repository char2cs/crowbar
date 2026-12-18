package worktree

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/internal/port"
)

type (
	Added             = checkout.Added
	BranchExistsError = fault.BranchExistsError
	Entry             = checkout.Entry
	Holder            = checkout.Holder
	Parent            = checkout.Parent
	RemoteBranch      = checkout.RemoteBranch
	Request           = port.Request
	Result            = port.Result
	Roots             = port.Roots
)

const (
	Free           = checkout.Free
	HeldByExternal = checkout.HeldByExternal
	HeldByHome     = checkout.HeldByHome
	HeldByManaged  = checkout.HeldByManaged
)
