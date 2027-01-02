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
	id = t.rows.Row(id)
	operation := "move folder " + id + " under " + parent
	if _, found := t.folders[id]; !found {
		return Tree{}, row.Missing(operation)
	}
	at, err := t.Landing(id, parent)
	if err != nil {
		return Tree{}, err
	}
	if err = t.checkFolderMove(id, at, working, operation); err != nil {
		return Tree{}, err
	}
	moved = t.filed(id, at)
	level := moved.rows.Parent(id)
	moved.arrange(row.Row{Kind: row.Folder, ID: id}, level, moved.storedIndex(id, level, index))
	return moved.revised(t), nil
}

func (t Tree) ReorderFolder(
	id string,
	index int,
	working threadview.Working,
) (
	reordered Tree,
	err error,
) {
	return t.MoveFolder(id, t.rows.Parent(id), index, working)
}

func (t Tree) filed(
	id string,
	at folder.Placement,
) Tree {
	moved := t.clone()
	stored := t.folders[id]
	stored.Parent = at.Folder
	moved.folders[id] = stored
	if own, found := t.rows.Thread(id); found {
		moved.hang(own, at.ParentThread)
	}
	return moved.linked()
}

func (t Tree) hang(
	id thread.ID,
	parent thread.ID,
) {
	placed := t.threads[id]
	placed.ParentThread = parent
	t.threads[id] = placed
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
	held, found := t.threads[id]
	operation := "move thread " + id.String() + " under " + to.Parent()
	if !found {
		return Tree{}, row.Missing(operation)
	}
	if err = t.checkThreadMove(id, to, working, operation); err != nil {
		return Tree{}, err
	}
	moved = t.clone()
	to.Order = held.Order
	moved.threads[id] = to
	moved = moved.linked()
	moving := moved.rowOf(id)
	level := moved.rows.Parent(moving.ID)
	staysInPlace := moving.Kind == row.Folder && level == t.rows.Parent(moving.ID)
	if staysInPlace {
		return moved.revised(t), nil
	}
	if index == folder.NoPosition {
		moved.add(moving, level, index)
		return moved.revised(t), nil
	}
	moved.arrange(moving, level, moved.storedIndex(moving.ID, level, index))
	return moved.revised(t), nil
}

func (t Tree) rowOf(
	id thread.ID,
) row.Row {
	at := t.rows.Row(id.String())
	if _, isFolder := t.folders[at]; isFolder {
		return row.Row{Kind: row.Folder, ID: at}
	}
	return row.Row{Kind: row.Thread, ID: at}
}

func (t Tree) Companions(
	id thread.ID,
) (
	companions []thread.ID,
) {
	from := t.threads[id].Folder
	for _, item := range t.rows.Below(id.String()) {
		placed, isThread := t.threads[thread.ID(item.ID)]
		if isThread && placed.Folder == from {
			companions = append(companions, thread.ID(item.ID))
		}
	}
	return companions
}

func (t Tree) checkFolderMove(
	id string,
	at folder.Placement,
	working threadview.Working,
	operation string,
) error {
	if t.Within(id, at.Parent()) {
		return row.Cycle(operation)
	}
	if err := t.refuseWorking(id, working, operation); err != nil {
		return err
	}
	moving := t.folders[id]
	moving.Parent = t.DrawnParent(moving.Parent)
	if err := t.checkDrag(moving, at.Folder, operation); err != nil {
		return err
	}
	return t.checkSharedRepo(id, at.ParentThread, operation)
}

func (t Tree) checkSharedRepo(
	id string,
	above thread.ID,
	operation string,
) error {
	if above == "" || above == t.ParentThread(id) {
		return nil
	}
	if t.repoOf(t.placeOf(above)) != t.repoOf(id) {
		return row.CrossOwner(operation)
	}
	return nil
}

func (t Tree) placeOf(
	id thread.ID,
) string {
	if at := t.rowOf(id); at.Kind == row.Folder {
		return at.ID
	}
	return t.threads[id].Folder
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
	if t.leavesItsRow(id, to) && t.Within(id.String(), to.Parent()) {
		return row.Cycle(operation)
	}
	if err := t.refuseWorking(id.String(), working, operation); err != nil {
		return err
	}
	return t.checkThreadRepo(id, to, operation)
}

func (t Tree) leavesItsRow(
	id thread.ID,
	to folder.Placement,
) bool {
	entersOwnFolder := to.ParentThread == "" && t.isHomeOf(to.Folder, id)
	staysUnderItsThread := to.ParentThread != "" && to.ParentThread == t.ParentThread(id.String())
	return !entersOwnFolder && !staysUnderItsThread
}

func (t Tree) isHomeOf(
	folderID string,
	id thread.ID,
) bool {
	stored, found := t.folders[folderID]
	return found && stored.ForThread() == id
}

func (t Tree) checkThreadRepo(
	id thread.ID,
	to folder.Placement,
	operation string,
) error {
	if t.isHomeOf(to.Folder, id) || t.repoOf(t.threads[id].Folder) == t.repoOf(to.Folder) {
		return nil
	}
	rowStays := t.rowOf(id).Kind == row.Thread && !t.leavesItsRow(id, to)
	if rowStays || !t.holdsCheckout(id) {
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
	hung := t.storedBelow(id)
	return slices.ContainsFunc(t.Folders(), func(stored folder.Folder) bool {
		return stored.ForThread() != "" && hung[stored.ForThread()]
	})
}

func (t Tree) storedBelow(
	id thread.ID,
) (
	hung map[thread.ID]bool,
) {
	children := map[thread.ID][]thread.ID{}
	for child, placed := range t.threads {
		children[placed.ParentThread] = append(children[placed.ParentThread], child)
	}
	hung = map[thread.ID]bool{}
	for open := []thread.ID{id}; len(open) > 0; open = open[1:] {
		if !hung[open[0]] {
			open = append(open, children[open[0]]...)
		}
		hung[open[0]] = true
	}
	return hung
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
