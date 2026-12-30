package subtree

import (
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

const takingAway = stream.OpRemove | stream.OpRename

type Anchor struct {
	Entries []string
	Touched func()
	Taken   func()
}

func (a Anchor) Holds(
	path string,
) bool {
	return slices.Contains(a.Entries, filepath.Clean(path))
}

func (a Anchor) Tell(
	op stream.Op,
) {
	if op&takingAway != 0 {
		a.Taken()
		return
	}
	a.Touched()
}
