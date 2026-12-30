package tree

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (t Tree) InsertFolder(
	added folder.Folder,
	index int,
) (
	inserted Tree,
	err error,
) {
	operation := "insert folder " + added.ID
	if err = t.checkNewFolder(added, operation); err != nil {
		return Tree{}, err
	}
	added.Rev = folder.FirstRev
	if added.Owner().IsUser() {
		added.Style.Label = strings.TrimSpace(added.Style.Label)
	}
	inserted = t.clone()
	inserted.folders[added.ID] = added
	inserted.add(row.Row{Kind: row.Folder, ID: added.ID}, added.Parent, index)
	return inserted.revised(t), nil
}

func (t Tree) InsertThread(
	id thread.ID,
	at folder.Placement,
	index int,
) (
	inserted Tree,
	err error,
) {
	operation := "insert thread " + id.String()
	if err = t.checkNewThread(id, at, operation); err != nil {
		return Tree{}, err
	}
	inserted = t.clone()
	inserted.threads[id] = at
	inserted.add(row.Row{Kind: row.Thread, ID: id.String()}, at.Parent(), index)
	return inserted.revised(t), nil
}

func (t Tree) checkNewFolder(
	added folder.Folder,
	operation string,
) error {
	if added.ID == "" {
		return row.Invalid(operation, "a folder needs an id")
	}
	if added.Space != t.space {
		return row.Invalid(operation, "a folder stays in its own Space")
	}
	if t.holds(added.ID) {
		return row.Exists(operation)
	}
	if t.ownsKey(added) {
		return row.KeyTaken(operation)
	}
	if err := checkStyle(added, operation); err != nil {
		return err
	}
	return t.checkFolderParent(added.Parent, operation)
}

func checkStyle(
	added folder.Folder,
	operation string,
) error {
	if added.Owner().IsUser() && strings.TrimSpace(added.Style.Label) == "" {
		return row.NameRequired(operation)
	}
	return added.Style.Check(operation)
}

func (t Tree) checkNewThread(
	id thread.ID,
	at folder.Placement,
	operation string,
) error {
	if id == "" {
		return row.Invalid(operation, "a thread needs an id")
	}
	if t.holds(id.String()) {
		return row.Exists(operation)
	}
	return t.checkThreadParents(at, operation)
}

func (t Tree) checkThreadParents(
	at folder.Placement,
	operation string,
) error {
	if err := t.checkFolderParent(at.Folder, operation); err != nil {
		return err
	}
	if at.ParentThread == "" {
		return nil
	}
	if _, found := t.threads[at.ParentThread]; !found {
		return row.Missing(operation)
	}
	return refuseRemoving(t.folders[t.standingIn(at.ParentThread)], operation)
}

func (t Tree) standingIn(
	id thread.ID,
) string {
	ancestors := t.ThreadAncestors(id)
	outermost := id
	if len(ancestors) > 0 {
		outermost = ancestors[len(ancestors)-1]
	}
	return t.threads[outermost].Folder
}

func refuseRemoving(
	stored folder.Folder,
	operation string,
) error {
	if stored.Removing {
		return row.Removing(operation)
	}
	return nil
}

func (t Tree) NewRowIndex(
	parent string,
) int {
	rows := t.Children(parent)
	newestFirst := t.folders[parent].Options.NewestFirst
	first := slices.IndexFunc(rows, func(item row.Row) bool {
		return item.Kind == row.Folder
	})
	if newestFirst && first >= 0 {
		return first
	}
	return len(rows)
}

func (t Tree) checkFolderParent(
	parent string,
	operation string,
) error {
	if parent == "" {
		return nil
	}
	if stored, found := t.folders[parent]; found {
		return refuseRemoving(stored, operation)
	}
	if _, found := t.threads[thread.ID(parent)]; found {
		return row.NotContainer(operation)
	}
	return row.Missing(operation)
}

func (t Tree) holds(
	id string,
) bool {
	_, isFolder := t.folders[id]
	_, isThread := t.threads[thread.ID(id)]
	return isFolder || isThread
}

func (t Tree) ownsKey(
	added folder.Folder,
) bool {
	if added.OwnerKey == "" {
		return false
	}
	for _, stored := range t.folders {
		if stored.Owner() == added.Owner() && stored.OwnerKey == added.OwnerKey {
			return true
		}
	}
	return false
}
