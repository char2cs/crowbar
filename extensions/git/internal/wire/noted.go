package wire

import (
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

func NewNotedRoots(
	call func() invocation.Call,
	book note.Reader,
) port.Roots {
	return func() (roots []string) {
		held, err := book.List(call().SpaceID)
		if err != nil {
			return nil
		}
		for _, kept := range held {
			roots = append(roots, filepath.Dir(kept.Path))
		}
		return roots
	}
}
