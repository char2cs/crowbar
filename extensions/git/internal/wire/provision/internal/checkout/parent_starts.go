package checkout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type ParentStarts interface {
	ParentStart(
		repo string,
		parent worktree.Parent,
	) string
}
