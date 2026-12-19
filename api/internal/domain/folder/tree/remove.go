package tree

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/refusal"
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
		return Tree{}, refusal.Missing(operation)
	}
	if err = t.refuseWorking(row.Row{Kind: row.Folder, ID: id}, working, operation); err != nil {
		return Tree{}, err
	}
	level := t.Children(stored.Parent)
	children := t.Children(id)
	removed = t.clone()
	delete(removed.folders, id)
	removed.adopt(id, stored.Parent)
	removed.number(promoted(level, children, id))
	return removed.revised(t), nil
}

func (t Tree) RemoveThread(
	id thread.ID,
	working threadview.Working,
) (
	removed Tree,
	gone []thread.ID,
	err error,
) {
	stored, found := t.threads[id]
	operation := "remove thread " + id.String()
	if !found {
		return Tree{}, nil, refusal.Missing(operation)
	}
	item := row.Row{Kind: row.Thread, ID: id.String()}
	if err = t.refuseWorking(item, working, operation); err != nil {
		return Tree{}, nil, err
	}
	removed = t.clone()
	for _, member := range t.subtreeOf(item) {
		delete(removed.threads, thread.ID(member.ID))
		gone = append(gone, thread.ID(member.ID))
	}
	removed.renumber(stored.Parent())
	return removed.revised(t), gone, nil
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
		return Tree{}, refusal.Missing(operation)
	}
	if stored.State.Kind != folder.StateReady {
		return Tree{}, refusal.NotReady(operation)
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
		return Tree{}, refusal.OwnerOnly("detach folders of " + owner.String())
	}
	detached = t.clone()
	for id, stored := range t.folders {
		if stored.Owner() == owner {
			detached.folders[id] = detachedOnce(stored)
		}
	}
	return detached, nil
}

func (t Tree) DrawnParent(
	parent string,
) string {
	if stored, found := t.folders[parent]; found && stored.Detached {
		return ""
	}
	return parent
}

func (t Tree) withDetached(
	stored folder.Folder,
) Tree {
	detached := t.clone()
	detached.folders[stored.ID] = detachedOnce(stored)
	return detached
}

func detachedOnce(f folder.Folder) folder.Folder {
	if f.Detached {
		return f
	}
	f.Detached = true
	f.Rev++
	return f
}
