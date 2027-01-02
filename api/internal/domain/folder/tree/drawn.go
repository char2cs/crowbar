package tree

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
)

func (t Tree) DrawnParent(
	parent string,
) string {
	at := parent
	for range len(t.folders) {
		stored, found := t.folders[at]
		if !found || !stored.Detached {
			return at
		}
		at = stored.Parent
	}
	return at
}

func (t Tree) Drawn(
	parent string,
) (
	rows []row.Row,
) {
	for _, child := range t.Children(parent) {
		rows = append(rows, t.drawnAs(child)...)
	}
	return rows
}

func (t Tree) drawnAs(
	item row.Row,
) []row.Row {
	if item.Kind == row.Folder && t.folders[item.ID].Detached {
		return t.Drawn(item.ID)
	}
	return []row.Row{item}
}

func (t Tree) storedIndex(
	moving string,
	parent string,
	drawn int,
) int {
	level, _ := t.slot(moving, parent, 0)
	isMoving := func(item row.Row) bool {
		return item.ID == moving
	}
	before := 0
	for index, item := range level {
		if drawn <= before {
			return index
		}
		before += len(slices.DeleteFunc(t.drawnAs(item), isMoving))
	}
	return len(level)
}

func (t Tree) DropIndex(
	moving string,
	drop folder.Drop,
) int {
	level := slices.DeleteFunc(t.Drawn(drop.At.Parent()), func(item row.Row) bool {
		return item.ID == moving
	})
	for _, next := range drop.Following {
		index := slices.IndexFunc(level, func(item row.Row) bool {
			return item.ID == next
		})
		if index >= 0 {
			return index
		}
	}
	if len(drop.Following) > 0 {
		return len(level)
	}
	return drop.At.Order
}
