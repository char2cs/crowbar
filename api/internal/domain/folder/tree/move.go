package tree

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/refusal"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (t Tree) MoveFolder(
	id string,
	parent string,
	index int,
	working threadview.Working,
) (
	moved Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "move folder " + id + " under " + parent
	if !found {
		return Tree{}, refusal.Missing(operation)
	}
	if err = t.checkFolderMove(stored, parent, working, operation); err != nil {
		return Tree{}, err
	}
	previousParent := stored.Parent
	stored.Parent = parent
	moved = t.clone()
	moved.folders[id] = stored
	moved.renumber(previousParent)
	moved.arrange(row.Row{Kind: row.Folder, ID: id}, parent, index)
	return moved.revised(t), nil
}

func (t Tree) MoveThread(
	id thread.ID,
	to folder.Placement,
	index int,
	working threadview.Working,
) (
	moved Tree,
	err error,
) {
	stored, found := t.threads[id]
	operation := "move thread " + id.String() + " under " + to.Parent()
	if !found {
		return Tree{}, refusal.Missing(operation)
	}
	if err = t.checkThreadMove(id, to, working, operation); err != nil {
		return Tree{}, err
	}
	moved = t.clone()
	moved.threads[id] = to
	moved.renumber(stored.Parent())
	moved.arrange(row.Row{Kind: row.Thread, ID: id.String()}, to.Parent(), index)
	return moved.revised(t), nil
}

func (t Tree) checkFolderMove(
	stored folder.Folder,
	parent string,
	working threadview.Working,
	operation string,
) error {
	if err := t.checkFolderParent(parent, operation); err != nil {
		return err
	}
	if t.inside(stored.ID, parent) {
		return refusal.Cycle(operation)
	}
	if err := t.refuseWorking(row.Row{Kind: row.Folder, ID: stored.ID}, working, operation); err != nil {
		return err
	}
	return t.checkDrag(stored, parent, operation)
}

func (t Tree) checkThreadMove(
	id thread.ID,
	to folder.Placement,
	working threadview.Working,
	operation string,
) error {
	if err := t.checkThreadParents(to, operation); err != nil {
		return err
	}
	if to.ParentThread != "" && t.inside(id.String(), to.ParentThread.String()) {
		return refusal.Cycle(operation)
	}
	return t.refuseWorking(row.Row{Kind: row.Thread, ID: id.String()}, working, operation)
}

func (t Tree) checkDrag(
	moved folder.Folder,
	parent string,
	operation string,
) error {
	if moved.Owner().IsUser() {
		return t.checkUserDrag(moved, parent, operation)
	}
	return t.checkOwnedDrag(moved, parent, operation)
}

func (t Tree) checkUserDrag(
	moved folder.Folder,
	parent string,
	operation string,
) error {
	before, _ := t.nearestOwned(moved.Parent)
	after, _ := t.nearestOwned(parent)
	if before.ID != after.ID {
		return refusal.CrossOwner(operation)
	}
	return nil
}

func (t Tree) checkOwnedDrag(
	moved folder.Folder,
	parent string,
	operation string,
) error {
	target, owned := t.nearestOwned(parent)
	_, nested := t.nearestOwned(moved.Parent)
	if !nested && owned {
		return refusal.CrossOwner(operation)
	}
	if nested && !t.sameOwnedTree(moved, target, parent) {
		return refusal.CrossOwner(operation)
	}
	return nil
}

func (t Tree) sameOwnedTree(
	moved folder.Folder,
	target folder.Folder,
	parent string,
) bool {
	if target.ID == "" || target.Owner() != moved.Owner() {
		return false
	}
	return target.ID == parent || t.ownedRoot(target).ID == t.ownedRoot(moved).ID
}

func (t Tree) nearestOwned(
	from string,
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
		if !stored.Owner().IsUser() {
			return stored, true
		}
		id = stored.Parent
	}
	return folder.Folder{}, false
}

func (t Tree) ownedRoot(
	owned folder.Folder,
) (
	root folder.Folder,
) {
	root = owned
	for range len(t.folders) + 1 {
		above, found := t.nearestOwned(root.Parent)
		if !found {
			return root
		}
		root = above
	}
	return root
}
