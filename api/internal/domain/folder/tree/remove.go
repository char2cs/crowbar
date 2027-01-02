package tree

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (t Tree) RemoveFolder(
	id string,
	working threadview.Working,
) (
	removed Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "remove folder " + id
	if !found {
		return Tree{}, row.Missing(operation)
	}
	if err = t.refuseWorking(id, working, operation); err != nil {
		return Tree{}, err
	}
	above := t.ParentThread(id)
	own, hasThread := t.rows.Thread(id)
	children := slices.DeleteFunc(t.Children(id), func(item row.Row) bool {
		return hasThread && t.ParentThread(item.ID) == own
	})
	removed = t.clone()
	delete(removed.folders, id)
	removed.adopt(id, stored.Parent)
	removed = removed.linked()
	for _, child := range children {
		removed.hangRow(child, above)
	}
	if hasThread {
		children = slices.Insert(children, 0, row.Row{Kind: row.Thread, ID: own.String()})
	}
	removed = removed.linked()
	removed.promote(t, id, children)
	return removed.revised(t), nil
}

func (t Tree) hangRow(
	item row.Row,
	above thread.ID,
) {
	if own, found := t.rows.Thread(item.ID); found {
		t.hang(own, above)
	}
}

func (t Tree) promote(
	from Tree,
	id string,
	children []row.Row,
) {
	level := from.rows.Parent(id)
	beside := slices.Clone(children)
	beside = slices.DeleteFunc(beside, func(item row.Row) bool {
		return t.rows.Parent(item.ID) != level
	})
	if len(beside) > 0 {
		t.number(promoted(from.Children(level), beside, id))
	}
	t.addLast(slices.DeleteFunc(children, func(item row.Row) bool {
		return t.rows.Parent(item.ID) == level
	}))
}

func (t Tree) RemoveThread(
	id thread.ID,
	working threadview.Working,
) (
	removed Tree,
	err error,
) {
	_, found := t.threads[id]
	operation := "remove thread " + id.String()
	if !found {
		return Tree{}, row.Missing(operation)
	}
	if working.IsWorking(id) {
		return Tree{}, row.SubtreeWorking(operation)
	}
	return t.withoutThread(id).revised(t), nil
}

func (t Tree) withoutThread(
	id thread.ID,
) (
	removed Tree,
) {
	item := t.rowOf(id)
	above := t.ParentThread(item.ID)
	if item.Kind == row.Folder {
		above = ""
	}
	removed = t.clone()
	delete(removed.threads, id)
	removed = removed.linked()
	var lifted []row.Row
	for _, child := range t.Children(item.ID) {
		if t.ParentThread(child.ID) == id {
			removed.hangRow(child, above)
			removed.fileBeside(t, child, id)
			lifted = append(lifted, child)
		}
	}
	removed = removed.linked()
	if item.Kind == row.Thread {
		removed.promote(t, item.ID, lifted)
		return removed
	}
	removed.settle(t, append(lifted, item))
	return removed
}

func (t Tree) fileBeside(
	from Tree,
	child row.Row,
	gone thread.ID,
) {
	stored, isFolder := t.folders[child.ID]
	place := from.threads[gone].Folder
	branch, _ := from.NearestOwned(place)
	given, _ := from.NearestOwned(stored.Parent)
	besidesGone := isFolder && branch.ID == given.ID && from.rowOf(gone).Kind == row.Thread
	if besidesGone && from.ParentThread(gone.String()) == "" {
		stored.Parent = place
		t.folders[child.ID] = stored
	}
}

func (t Tree) settle(
	from Tree,
	rows []row.Row,
) {
	t.addLast(slices.DeleteFunc(rows, func(item row.Row) bool {
		return t.rows.Parent(item.ID) == from.rows.Parent(item.ID)
	}))
}

func (t Tree) adopt(
	from string,
	to string,
) {
	for id, stored := range t.folders {
		if stored.Parent == from {
			stored.Parent = to
			t.folders[id] = stored
		}
	}
	for id, placed := range t.threads {
		if placed.Folder == from {
			placed.Folder = to
			t.threads[id] = placed
		}
	}
}

func promoted(
	level []row.Row,
	children []row.Row,
	removed string,
) (
	ordered []row.Row,
) {
	for _, sibling := range level {
		if sibling.ID == removed {
			ordered = append(ordered, children...)
			continue
		}
		ordered = append(ordered, sibling)
	}
	return ordered
}

func (t Tree) Detach(
	id string,
) (
	detached Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "detach folder " + id
	if !found {
		return Tree{}, row.Missing(operation)
	}
	if stored.State.Kind != folder.StateReady {
		return Tree{}, row.NotReady(operation)
	}
	return t.withDetached(stored), nil
}

func (t Tree) DetachOwnedBy(
	owner folder.Owner,
) (
	detached Tree,
	err error,
) {
	if owner.IsUser() {
		return Tree{}, row.OwnerOnly("detach folders of " + owner.String())
	}
	detached = t.clone()
	for id, stored := range t.folders {
		if stored.Owner() == owner {
			detached.folders[id] = detachedOnce(stored)
		}
	}
	return detached.linked(), nil
}

func (t Tree) withDetached(
	stored folder.Folder,
) Tree {
	detached := t.clone()
	detached.folders[stored.ID] = detachedOnce(stored)
	return detached.linked()
}

func detachedOnce(f folder.Folder) folder.Folder {
	if f.Detached {
		return f
	}
	f.Detached = true
	f.Rev++
	return f
}
