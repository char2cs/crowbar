package tree

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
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
		return Tree{}, row.Missing(operation)
	}
	parent = t.DrawnParent(parent)
	drawn := stored
	drawn.Parent = t.DrawnParent(stored.Parent)
	if err = t.checkFolderMove(drawn, parent, working, operation); err != nil {
		return Tree{}, err
	}
	stored.Parent = parent
	moved = t.clone()
	moved.folders[id] = stored
	moved.arrange(row.Row{Kind: row.Folder, ID: id}, parent, t.storedIndex(id, parent, index))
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
	_, found := t.threads[id]
	operation := "move thread " + id.String() + " under " + to.Parent()
	if !found {
		return Tree{}, row.Missing(operation)
	}
	if err = t.checkThreadMove(id, to, working, operation); err != nil {
		return Tree{}, err
	}
	moved = t.clone()
	moved.threads[id] = to
	moving := row.Row{Kind: row.Thread, ID: id.String()}
	if index == folder.NoPosition {
		moved.add(moving, to.Parent(), index)
		return moved.revised(t), nil
	}
	moved.arrange(moving, to.Parent(), t.storedIndex(moving.ID, to.Parent(), index))
	return moved.revised(t), nil
}

func (t Tree) Companions(
	id thread.ID,
) (
	companions []thread.ID,
) {
	from := t.threads[id].Folder
	for _, item := range t.descendants(id.String()) {
		placed, isThread := t.threads[thread.ID(item.ID)]
		if isThread && placed.Folder == from {
			companions = append(companions, thread.ID(item.ID))
		}
	}
	return companions
}

func (t Tree) checkFolderMove(
	stored folder.Folder,
	parent string,
	working threadview.Working,
	operation string,
) error {
	if stored.Options.Fixed {
		return row.Fixed(operation)
	}
	if err := refuseRemoving(stored, operation); err != nil {
		return err
	}
	if err := t.checkFolderParent(parent, operation); err != nil {
		return err
	}
	if t.inside(stored.ID, parent) {
		return row.Cycle(operation)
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
		return row.Cycle(operation)
	}
	if err := t.refuseWorking(row.Row{Kind: row.Thread, ID: id.String()}, working, operation); err != nil {
		return err
	}
	return t.checkThreadRepo(id, to, operation)
}

func (t Tree) checkThreadRepo(
	id thread.ID,
	to folder.Placement,
	operation string,
) error {
	if t.repoOf(t.threads[id].Folder) == t.repoOf(to.Folder) || !t.holdsCheckout(id) {
		return nil
	}
	return row.CrossOwner(operation)
}

func (t Tree) repoOf(
	folderID string,
) string {
	owned, found := t.NearestOwned(folderID)
	if !found {
		return ""
	}
	return t.ownedRoot(owned).ID
}

func (t Tree) holdsCheckout(
	id thread.ID,
) bool {
	held := map[thread.ID]bool{id: true}
	for _, item := range t.descendants(id.String()) {
		if item.Kind == row.Thread {
			held[thread.ID(item.ID)] = true
			continue
		}
		if !t.folders[item.ID].Owner().IsUser() {
			return true
		}
	}
	return slices.ContainsFunc(t.Folders(), func(stored folder.Folder) bool {
		return held[stored.ForThread()]
	})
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
	before, _ := t.NearestOwned(moved.Parent)
	after, _ := t.NearestOwned(parent)
	if before.ID != after.ID {
		return row.CrossOwner(operation)
	}
	return nil
}

func (t Tree) checkOwnedDrag(
	moved folder.Folder,
	parent string,
	operation string,
) error {
	target, owned := t.NearestOwned(parent)
	_, nested := t.NearestOwned(moved.Parent)
	if !nested && owned {
		return row.CrossOwner(operation)
	}
	if nested && !t.sameOwnedTree(moved, target, parent) {
		return row.CrossOwner(operation)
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

func (t Tree) ownedRoot(
	owned folder.Folder,
) (
	root folder.Folder,
) {
	root = owned
	for range len(t.folders) + 1 {
		above, found := t.NearestOwned(root.Parent)
		if !found {
			return root
		}
		root = above
	}
	return root
}
