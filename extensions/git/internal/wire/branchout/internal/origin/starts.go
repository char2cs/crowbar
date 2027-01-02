package origin

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Starts interface {
	ParentStart(
		repo string,
		parent checkout.Parent,
	) string
}
