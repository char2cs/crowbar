package tree

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree/internal/graph"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (t Tree) graph() graph.Graph {
	return graph.New(t.folders, t.threads)
}

func (t Tree) Children(
	parent string,
) []row.Row {
	return t.graph().Children(parent)
}

func (t Tree) Home(
	id thread.ID,
) string {
	at := t.rowOf(id)
	if at.Kind == row.Folder {
		return at.ID
	}
	return ""
}

func (t Tree) ParentThread(
	id string,
) thread.ID {
	return t.graph().ParentThread(id)
}

func (t Tree) ParentThreads() (
	parents map[string]thread.ID,
) {
	rows := t.graph()
	parents = make(map[string]thread.ID, len(t.folders))
	for id := range t.folders {
		parents[id] = rows.ParentThread(id)
	}
	return parents
}

func (t Tree) Covers(
	root string,
) (
	ids []string,
) {
	rows := t.graph()
	ids = []string{rows.Row(root)}
	for _, item := range rows.Below(root) {
		ids = append(ids, item.ID)
	}
	for _, own := range t.ThreadsIn(root) {
		ids = append(ids, own.String())
	}
	return ids
}

func (t Tree) IsVacant(
	id string,
) bool {
	return len(t.Children(id)) == 0 && !t.HoldsThreads(id)
}

func (t Tree) ThreadsIn(
	id string,
) (
	threads []thread.ID,
) {
	rows := t.graph()
	if own, found := rows.Thread(id); found {
		threads = append(threads, own)
	}
	for _, item := range rows.Below(id) {
		if own, found := rows.Thread(item.ID); found {
			threads = append(threads, own)
		}
	}
	return threads
}

func (t Tree) ThreadsAbove(
	id string,
) (
	threads []thread.ID,
) {
	rows := t.graph()
	for _, above := range rows.Above(id) {
		if own, found := rows.Thread(above); found {
			threads = append(threads, own)
		}
	}
	return threads
}

func (t Tree) Within(
	root string,
	id string,
) bool {
	rows := t.graph()
	return rows.Row(root) == rows.Row(id) || slices.Contains(rows.Above(id), rows.Row(root))
}

func (t Tree) add(
	added row.Row,
	parent string,
	index int,
) {
	level, index := t.slot(added.ID, parent, index)
	if order, free := freeOrder(level, index); free {
		t.setOrder(added, order)
		return
	}
	t.number(slices.Insert(level, index, added))
}

func (t Tree) arrange(
	moving row.Row,
	parent string,
	index int,
) {
	level, index := t.slot(moving.ID, parent, index)
	t.number(slices.Insert(level, index, moving))
}

func (t Tree) slot(
	id string,
	parent string,
	index int,
) (
	level []row.Row,
	clamped int,
) {
	level = slices.DeleteFunc(t.Children(parent), func(item row.Row) bool {
		return item.ID == id
	})
	return level, max(0, min(index, len(level)))
}

func freeOrder(
	level []row.Row,
	index int,
) (
	order int,
	free bool,
) {
	if len(level) == 0 {
		return 0, true
	}
	if index == 0 {
		return level[0].Order - 1, true
	}
	order = level[index-1].Order + 1
	return order, index == len(level) || order < level[index].Order
}

func (t Tree) number(
	rows []row.Row,
) {
	for order, item := range rows {
		t.setOrder(item, order)
	}
}

func (t Tree) setOrder(
	item row.Row,
	order int,
) {
	if item.Kind == row.Folder {
		stored := t.folders[item.ID]
		stored.Order = order
		t.folders[item.ID] = stored
		return
	}
	threadID := thread.ID(item.ID)
	placed := t.threads[threadID]
	placed.Order = order
	t.threads[threadID] = placed
}

func (t Tree) refuseWorking(
	id string,
	working threadview.Working,
	operation string,
) error {
	if slices.ContainsFunc(t.ThreadsIn(id), working.IsWorking) {
		return row.SubtreeWorking(operation)
	}
	return nil
}

func (t Tree) OwnedBy(
	owner folder.Owner,
) (
	owned []folder.Folder,
) {
	for _, candidate := range t.Folders() {
		if candidate.Owner() == owner {
			owned = append(owned, candidate)
		}
	}
	return owned
}

func (t Tree) Owned(
	owner folder.Owner,
	key folder.Key,
) (
	stored folder.Folder,
	found bool,
) {
	for _, candidate := range t.OwnedBy(owner) {
		if folder.Key(candidate.OwnerKey) == key {
			return candidate, true
		}
	}
	return folder.Folder{}, false
}

func (t Tree) ThreadSubtree(
	id thread.ID,
) []thread.ID {
	return t.withPlainThreads(id, map[thread.ID]struct{}{})
}

func (t Tree) withPlainThreads(
	id thread.ID,
	seen map[thread.ID]struct{},
) (
	members []thread.ID,
) {
	seen[id] = struct{}{}
	members = []thread.ID{id}
	for _, item := range t.Children(id.String()) {
		child := thread.ID(item.ID)
		hangsHere := item.Kind == row.Thread && t.threads[child].ParentThread == id
		if _, visited := seen[child]; hangsHere && !visited {
			members = append(members, t.withPlainThreads(child, seen)...)
		}
	}
	return members
}

func (t Tree) ThreadAncestors(
	id thread.ID,
) (
	ancestors []thread.ID,
) {
	seen := map[thread.ID]bool{id: true}
	for at := id; ; {
		parent := t.threads[at].ParentThread
		if parent == "" || seen[parent] {
			return ancestors
		}
		seen[parent] = true
		ancestors = append(ancestors, parent)
		at = parent
	}
}

func (t Tree) PathOf(
	id string,
) string {
	seen := map[string]bool{}
	for at := id; at != "" && !seen[at]; {
		seen[at] = true
		stored, found := t.folders[at]
		if !found {
			return ""
		}
		if stored.Path != "" {
			return stored.Path
		}
		at = stored.Parent
	}
	return ""
}
