package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Resolve func(
	repo string,
	branch string,
) (
	holder checkout.Holder,
	err error,
)
