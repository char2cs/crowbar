package folder

import (
	"cmp"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Tree struct {
	space   string
	folders map[string]Folder
	threads map[domain.ThreadID]Placement
}

func Empty(
	space string,
) Tree {
	return Tree{
		space:   space,
		folders: map[string]Folder{},
		threads: map[domain.ThreadID]Placement{},
	}
}

func Load(
	space string,
	folders []Folder,
	threads map[domain.ThreadID]Placement,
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
	folder Folder,
	found bool,
) {
	folder, found = t.folders[id]
	return folder, found
}

func (t Tree) Placement(
	id domain.ThreadID,
) (
	placement Placement,
	found bool,
) {
	placement, found = t.threads[id]
	return placement, found
}

func (t Tree) Folders() []Folder {
	return slices.SortedFunc(maps.Values(t.folders), compareFolders)
}

func (t Tree) Placements() map[domain.ThreadID]Placement {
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
		if known && !current.placedLike(previous) {
			current.Rev = previous.Rev + 1
			t.folders[id] = current
		}
	}
	return t
}

func compareFolders(
	a Folder,
	b Folder,
) int {
	return cmp.Compare(a.ID, b.ID)
}
