package tree

import (
	"cmp"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Tree struct {
	space   string
	folders map[string]folder.Folder
	threads map[thread.ID]folder.Placement
}

func Empty(
	space string,
) Tree {
	return Tree{
		space:   space,
		folders: map[string]folder.Folder{},
		threads: map[thread.ID]folder.Placement{},
	}
}

func Load(
	space string,
	folders []folder.Folder,
	threads map[thread.ID]folder.Placement,
) Tree {
	loaded := Empty(space)
	for _, stored := range folders {
		loaded.folders[stored.ID] = stored
	}
	maps.Copy(loaded.threads, threads)
	return loaded
}

func (t Tree) Space() string {
	return t.space
}

func (t Tree) Folder(
	id string,
) (
	stored folder.Folder,
	found bool,
) {
	stored, found = t.folders[id]
	return stored, found
}

func (t Tree) Placement(
	id thread.ID,
) (
	placement folder.Placement,
	found bool,
) {
	placement, found = t.threads[id]
	return placement, found
}

func (t Tree) Folders() []folder.Folder {
	return slices.SortedFunc(maps.Values(t.folders), compareFolders)
}

func (t Tree) Placements() map[thread.ID]folder.Placement {
	return maps.Clone(t.threads)
}

func (t Tree) clone() Tree {
	return Tree{
		space:   t.space,
		folders: maps.Clone(t.folders),
		threads: maps.Clone(t.threads),
	}
}

func (t Tree) revised(
	from Tree,
) Tree {
	for id, current := range t.folders {
		previous, known := from.folders[id]
		if known && !current.PlacedLike(previous) {
			current.Rev = previous.Rev + 1
			t.folders[id] = current
		}
	}
	return t
}

func compareFolders(
	a folder.Folder,
	b folder.Folder,
) int {
	return cmp.Compare(a.ID, b.ID)
}
