package tree

import (
	"cmp"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree/internal/graph"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Tree struct {
	space   string
	folders map[string]folder.Folder
	threads map[thread.ID]folder.Placement
	rows    graph.Graph
}

func Empty(
	space string,
) Tree {
	return Tree{
		space:   space,
		folders: map[string]folder.Folder{},
		threads: map[thread.ID]folder.Placement{},
	}.linked()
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
	return loaded.linked()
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

func (t Tree) NearestOwned(
	from string,
) (
	nearest folder.Folder,
	found bool,
) {
	return t.nearest(from, ownedByExtension)
}

func (t Tree) NearestOwnedBy(
	owner folder.Owner,
	from string,
) (
	nearest folder.Folder,
	found bool,
) {
	return t.nearest(from, func(stored folder.Folder) bool {
		return stored.Owner() == owner
	})
}

func (t Tree) nearest(
	from string,
	wanted func(folder.Folder) bool,
) (
	nearest folder.Folder,
	found bool,
) {
	id := from
	for range len(t.folders) + 1 {
		stored, known := t.folders[id]
		if !known {
			return folder.Folder{}, false
		}
		if wanted(stored) {
			return stored, true
		}
		id = stored.Parent
	}
	return folder.Folder{}, false
}

func ownedByExtension(
	stored folder.Folder,
) bool {
	return !stored.Owner().IsUser()
}

func (t Tree) clone() Tree {
	return Tree{
		space:   t.space,
		folders: maps.Clone(t.folders),
		threads: maps.Clone(t.threads),
	}
}

func (t Tree) linked() Tree {
	t.rows = graph.New(t.folders, t.threads)
	return t
}

func (t Tree) revised(
	from Tree,
) Tree {
	revised := t.linked()
	for id, current := range t.folders {
		previous, known := from.folders[id]
		staysPut := current.PlacedLike(previous) && revised.ParentThread(id) == from.ParentThread(id)
		if known && !staysPut {
			current.Rev = previous.Rev + 1
			revised.folders[id] = current
		}
	}
	return revised
}

func compareFolders(
	a folder.Folder,
	b folder.Folder,
) int {
	return cmp.Compare(a.ID, b.ID)
}
