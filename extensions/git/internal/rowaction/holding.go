package rowaction

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type holding struct {
	holder checkout.Holder
	root   string
	known  bool
}
