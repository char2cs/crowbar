package worktree

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/internal/checkout"
)

type (
	Added = checkout.Added
)

const (
	Free           = checkout.Free
	HeldByExternal = checkout.HeldByExternal
	HeldByHome     = checkout.HeldByHome
	HeldByManaged  = checkout.HeldByManaged
)
