package tree

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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

func (t Tree) Position(
	id string,
) int {
	rows := t.graph()
	return slices.IndexFunc(t.Drawn(t.DrawnParent(rows.Parent(id))), func(item row.Row) bool {
		return item.ID == rows.Row(id)
	})
}

func (t Tree) StaysUnder(
	id string,
	parent string,
) bool {
	rows := t.graph()
	return rows.Row(t.DrawnParent(parent)) == t.DrawnParent(rows.Parent(id))
}

func (t Tree) Landing(
	id string,
	parent string,
) (
	at folder.Placement,
	err error,
) {
	rows := t.graph()
	stored := t.folders[rows.Row(id)]
	above := thread.ID(t.DrawnParent(parent))
	home := rows.Row(above.String())
	_, hangs := rows.Thread(stored.ID)
	_, underThread := t.threads[above]
	if t.StaysUnder(id, parent) {
		return folder.Placement{Folder: t.DrawnParent(stored.Parent), ParentThread: t.keptThread(id, above)}, nil
	}
	operation := "move folder " + stored.ID + " under " + parent
	_, isContainer := t.folders[home]
	landsInFolder := !underThread || (!hangs && isContainer)
	if landsInFolder {
		return folder.Placement{Folder: home}, t.checkFolderParent(home, operation)
	}
	if !hangs {
		return folder.Placement{}, row.NotContainer(operation)
	}
	if isContainer {
		return folder.Placement{Folder: home, ParentThread: above}, nil
	}
	branch, _ := t.NearestOwned(stored.Parent)
	return folder.Placement{Folder: branch.ID, ParentThread: above}, nil
}

func (t Tree) keptThread(
	id string,
	named thread.ID,
) thread.ID {
	rows := t.graph()
	_, hangs := rows.Thread(id)
	if _, isThread := t.threads[named]; isThread && hangs {
		return named
	}
	return rows.ParentThread(id)
}
