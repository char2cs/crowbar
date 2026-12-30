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
	if err = refuseRemoving(stored, operation); err != nil {
		return Tree{}, err
	}
	if err = t.refuseWorking(row.Row{Kind: row.Folder, ID: id}, working, operation); err != nil {
		return Tree{}, err
	}
	level := t.Children(stored.Parent)
	children := t.Children(id)
	removed = t.clone()
	delete(removed.folders, id)
	removed.adopt(id, stored.Parent)
	if len(children) > 0 {
		removed.number(promoted(level, children, id))
	}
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
	_, found := t.threads[id]
	operation := "remove thread " + id.String()
	if !found {
		return Tree{}, nil, row.Missing(operation)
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
	return removed.revised(t), gone, nil
}

func (t Tree) MarkRemoving(
	id string,
) (
	marked Tree,
	err error,
) {
	return t.withRemoving(id, "mark folder "+id+" for removal", func(member folder.Folder) folder.Folder {
		member.Removing = true
		return member
	})
}

func (t Tree) UnmarkRemoving(
	id string,
) (
	unmarked Tree,
	err error,
) {
	return t.withRemoving(id, "abandon removing folder "+id, func(member folder.Folder) folder.Folder {
		member.Removing = false
		return member
	})
}

func (t Tree) withRemoving(
	id string,
	operation string,
	change func(folder.Folder) folder.Folder,
) (
	changed Tree,
	err error,
) {
	stored, found := t.folders[id]
	if !found {
		return Tree{}, row.Missing(operation)
	}
	changed = t.clone()
	for _, member := range t.foldersOf(stored) {
		changed.folders[member.ID] = change(member)
	}
	return changed, nil
}

func (t Tree) foldersOf(
	root folder.Folder,
) (
	members []folder.Folder,
) {
	members = []folder.Folder{root}
	for _, item := range t.descendants(root.ID) {
		if item.Kind == row.Folder {
			members = append(members, t.folders[item.ID])
		}
	}
	return members
}

func (t Tree) ThreadsUnder(
	id string,
) (
	threads []thread.ID,
) {
	for _, item := range t.descendants(id) {
		if item.Kind == row.Thread {
			threads = append(threads, thread.ID(item.ID))
		}
	}
	return threads
}

func (t Tree) Lift(
	id string,
	kept []thread.ID,
	was Tree,
) (
	lifted Tree,
	err error,
) {
	if _, found := t.folders[id]; !found {
		return Tree{}, row.Missing("lift the chats of folder " + id)
	}
	under := was.ThreadsUnder(id)
	lifted = t.clone()
	top := 0
	for _, member := range under {
		if !slices.Contains(kept, member) {
			lifted.leaveIn(id, member, kept)
			continue
		}
		parent := was.keptAncestor(member, under, kept)
		if parent != "" {
			lifted.nest(member, parent)
			continue
		}
		lifted.threads[member] = folder.Placement{}
		lifted.add(row.Row{Kind: row.Thread, ID: member.String()}, "", top)
		top++
	}
	return lifted.revised(t), nil
}

func (t Tree) keptAncestor(
	id thread.ID,
	under []thread.ID,
	kept []thread.ID,
) thread.ID {
	for _, ancestor := range t.ThreadAncestors(id) {
		if slices.Contains(under, ancestor) && slices.Contains(kept, ancestor) {
			return ancestor
		}
	}
	return ""
}

func (t Tree) nest(
	id thread.ID,
	parent thread.ID,
) {
	placed := t.threads[id]
	if placed.ParentThread == parent {
		placed.Folder = ""
		t.threads[id] = placed
		return
	}
	t.threads[id] = folder.Placement{ParentThread: parent}
	t.add(row.Row{Kind: row.Thread, ID: id.String()}, parent.String(), len(t.threads))
}

func (t Tree) leaveIn(
	folderID string,
	id thread.ID,
	kept []thread.ID,
) {
	if !slices.Contains(kept, t.threads[id].ParentThread) {
		return
	}
	t.threads[id] = folder.Placement{Folder: folderID}
	t.add(row.Row{Kind: row.Thread, ID: id.String()}, folderID, len(t.threads))
}

func (t Tree) RemoveSubtree(
	id string,
	doomed []thread.ID,
) (
	removed Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "remove folder " + id + " with its chats"
	if !found {
		return Tree{}, row.Missing(operation)
	}
	arrived := slices.ContainsFunc(t.ThreadsUnder(id), func(member thread.ID) bool {
		return !slices.Contains(doomed, member)
	})
	if arrived {
		return Tree{}, row.Arrived(operation)
	}
	removed = t.clone()
	for _, member := range doomed {
		delete(removed.threads, member)
	}
	for _, member := range t.foldersOf(stored) {
		delete(removed.folders, member.ID)
	}
	return removed.revised(t), nil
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
	return detached, nil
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
