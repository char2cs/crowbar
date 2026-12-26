package checkout

import (
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type ParentStarts interface {
	ParentStart(
		repo string,
		parent checkout.Parent,
	) string
}
