package tree

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (t Tree) Children(
	parent string,
) (
	rows []row.Row,
) {
	for id, stored := range t.folders {
		if stored.Parent == parent {
			rows = append(rows, row.Row{Kind: row.Folder, ID: id, Order: stored.Order})
		}
	}
	for id, placed := range t.threads {
		if placed.Parent() == parent {
			rows = append(rows, row.Row{Kind: row.Thread, ID: id.String(), Order: placed.Order})
		}
	}
	slices.SortFunc(rows, compareRows)
	return rows
}

func compareRows(
	a row.Row,
	b row.Row,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.ID, b.ID))
}

func (t Tree) descendants(
	parent string,
) (
	rows []row.Row,
) {
	for _, child := range t.Children(parent) {
		rows = append(rows, child)
		rows = append(rows, t.descendants(child.ID)...)
	}
	return rows
}

func (t Tree) inside(
	root string,
	candidate string,
) bool {
	if root == candidate {
		return true
	}
	return slices.ContainsFunc(t.descendants(root), func(item row.Row) bool {
		return item.ID == candidate
	})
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

func (t Tree) subtreeOf(
	item row.Row,
) []row.Row {
	return append([]row.Row{item}, t.descendants(item.ID)...)
}

func (t Tree) refuseWorking(
	item row.Row,
	working threadview.Working,
	operation string,
) error {
	for _, member := range t.subtreeOf(item) {
		if member.Kind == row.Thread && working.IsWorking(thread.ID(member.ID)) {
			return row.SubtreeWorking(operation)
		}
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
) (
	members []thread.ID,
) {
	members = []thread.ID{id}
	for _, item := range t.descendants(id.String()) {
		if item.Kind == row.Thread {
			members = append(members, thread.ID(item.ID))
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
