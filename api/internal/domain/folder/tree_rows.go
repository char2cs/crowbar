package folder

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (t Tree) Children(
	parent string,
) (
	rows []Row,
) {
	for id, stored := range t.folders {
		if stored.Parent == parent {
			rows = append(rows, Row{Kind: RowFolder, ID: id, Order: stored.Order})
		}
	}
	for id, placed := range t.threads {
		if placed.Parent() == parent {
			rows = append(rows, Row{Kind: RowThread, ID: id.String(), Order: placed.Order})
		}
	}
	slices.SortFunc(rows, compareRows)
	return rows
}

func compareRows(
	a Row,
	b Row,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.ID, b.ID))
}

func (t Tree) descendants(
	parent string,
) (
	rows []Row,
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
	return slices.ContainsFunc(t.descendants(root), func(row Row) bool {
		return row.ID == candidate
	})
}

func (t Tree) arrange(
	moving Row,
	parent string,
	index int,
) {
	level := slices.DeleteFunc(t.Children(parent), func(row Row) bool {
		return row.ID == moving.ID
	})
	index = max(0, min(index, len(level)))
	t.number(slices.Insert(level, index, moving))
}

func (t Tree) renumber(
	parent string,
) {
	t.number(t.Children(parent))
}

func (t Tree) number(
	rows []Row,
) {
	for order, row := range rows {
		t.setOrder(row, order)
	}
}

func (t Tree) setOrder(
	row Row,
	order int,
) {
	if row.Kind == RowFolder {
		stored := t.folders[row.ID]
		stored.Order = order
		t.folders[row.ID] = stored
		return
	}
	thread := domain.ThreadID(row.ID)
	placed := t.threads[thread]
	placed.Order = order
	t.threads[thread] = placed
}

func (t Tree) subtreeOf(
	row Row,
) []Row {
	return append([]Row{row}, t.descendants(row.ID)...)
}

func (t Tree) refuseWorking(
	row Row,
	working Working,
	operation string,
) error {
	for _, member := range t.subtreeOf(row) {
		if member.Kind == RowThread && working.IsWorking(domain.ThreadID(member.ID)) {
			return subtreeWorking(operation)
		}
	}
	return nil
}
