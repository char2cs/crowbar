package drift

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
)

type position struct {
	key      string
	path     string
	standing repo.Worktree
	base     string
}
