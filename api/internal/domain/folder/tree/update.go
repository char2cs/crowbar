package tree

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (t Tree) Update(
	id string,
	update Update,
) (
	updated Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "update folder " + id
	if !found {
		return Tree{}, row.Missing(operation)
	}
	if err = t.checkUpdate(stored, update, operation); err != nil {
		return Tree{}, err
	}
	written, takesSeat := t.seated(updatedBy(stored, update))
	updated = t.clone()
	updated.folders[id] = written
	updated.hangNearest(t, id)
	updated = updated.linked()
	level := updated.rows.Parent(id)
	if !takesSeat && level != t.rows.Parent(id) {
		updated.arrange(row.Row{Kind: row.Folder, ID: id}, level, len(updated.Children(level)))
	}
	return updated.revised(t), nil
}

func (t Tree) hangNearest(
	from Tree,
	id string,
) {
	before, _ := from.NearestOwned(from.folders[id].Parent)
	branch, _ := t.NearestOwned(t.folders[id].Parent)
	own, _ := from.rows.Thread(id)
	if from.ParentThread(id) == "" || before.ID == branch.ID {
		return
	}
	t.hang(own, from.nearestOn(branch.ID, id))
}

func (t Tree) nearestOn(
	branchID string,
	id string,
) thread.ID {
	for _, above := range t.rows.Above(id) {
		if above == branchID {
			own, _ := t.rows.Thread(above)
			return own
		}
		placed, isThread := t.threads[thread.ID(above)]
		stands, _ := t.NearestOwned(placed.Folder)
		if isThread && stands.ID == branchID {
			return thread.ID(above)
		}
	}
	return ""
}

func (t Tree) checkUpdate(
	stored folder.Folder,
	update Update,
	operation string,
) error {
	if update.Rev != stored.Rev {
		return row.Stale(operation)
	}
	if err := update.Style.Check(operation); err != nil {
		return err
	}
	if err := checkForThread(stored, update, operation); err != nil {
		return err
	}
	if t.pathLocked(stored, update) {
		return row.PathHeld(operation)
	}
	return t.checkReparent(stored, update, operation)
}

func checkForThread(
	stored folder.Folder,
	update Update,
	operation string,
) error {
	replaces := update.ForThread != "" && update.ForThread != stored.ForThread()
	if stored.ForThread() != "" && replaces {
		return row.ForThreadOnce(operation)
	}
	return nil
}

func (t Tree) pathLocked(
	stored folder.Folder,
	update Update,
) bool {
	changes := stored.Path != "" && stored.Path != update.Path
	return changes && t.HoldsThreads(stored.ID)
}

func (t Tree) HoldsThreads(
	folderID string,
) bool {
	for _, placed := range t.threads {
		if placed.Folder == folderID {
			return true
		}
	}
	return false
}

func (t Tree) checkReparent(
	stored folder.Folder,
	update Update,
	operation string,
) error {
	if update.Parent == stored.Parent {
		return nil
	}
	if err := t.checkFolderParent(update.Parent, operation); err != nil {
		return err
	}
	if t.Within(stored.ID, update.Parent) {
		return row.Cycle(operation)
	}
	return nil
}

func updatedBy(
	f folder.Folder,
	update Update,
) folder.Folder {
	f.Parent = update.Parent
	f.Path = update.Path
	f.Style = update.Style
	f.State = update.State
	f.Detached = false
	f.Rev++
	if update.ForThread != "" {
		f = folder.Restore(f, f.Owner(), update.ForThread)
	}
	return f
}

func (t Tree) Rename(
	id string,
	label string,
) (
	renamed Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "rename folder " + id
	if !found {
		return Tree{}, row.Missing(operation)
	}
	if !stored.Owner().IsUser() {
		return Tree{}, row.OwnerOnly(operation)
	}
	label = strings.TrimSpace(label)
	if label == "" {
		return Tree{}, row.NameRequired(operation)
	}
	stored.Style.Label = label
	stored.Rev++
	renamed = t.clone()
	renamed.folders[id] = stored
	return renamed.linked(), nil
}

type Update struct {
	Rev       uint64
	Parent    string
	Path      string
	Style     style.Style
	State     folder.State
	ForThread thread.ID
}
