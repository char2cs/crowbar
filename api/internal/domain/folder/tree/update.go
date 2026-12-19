package tree

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/refusal"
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
		return Tree{}, refusal.Missing(operation)
	}
	if err = t.checkUpdate(stored, update, operation); err != nil {
		return Tree{}, err
	}
	previousParent := stored.Parent
	stored = updatedBy(stored, update)
	updated = t.clone()
	updated.folders[id] = stored
	if previousParent != update.Parent {
		updated.renumber(previousParent)
		updated.arrange(row.Row{Kind: row.Folder, ID: id}, update.Parent, len(t.Children(update.Parent)))
	}
	return updated.revised(t), nil
}

func (t Tree) checkUpdate(
	stored folder.Folder,
	update Update,
	operation string,
) error {
	if update.Rev != stored.Rev {
		return refusal.Stale(operation)
	}
	if err := update.Style.Check(operation); err != nil {
		return err
	}
	if err := checkForThread(stored, update, operation); err != nil {
		return err
	}
	if t.pathLocked(stored, update) {
		return refusal.PathHeld(operation)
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
		return refusal.ForThreadOnce(operation)
	}
	return nil
}

func (t Tree) pathLocked(
	stored folder.Folder,
	update Update,
) bool {
	changes := stored.Path != "" && stored.Path != update.Path
	return changes && t.holdsThreads(stored.ID)
}

func (t Tree) holdsThreads(
	folder string,
) bool {
	for _, placed := range t.threads {
		if placed.Folder == folder {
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
	if t.inside(stored.ID, update.Parent) {
		return refusal.Cycle(operation)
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
		return Tree{}, refusal.Missing(operation)
	}
	if !stored.Owner().IsUser() {
		return Tree{}, refusal.OwnerOnly(operation)
	}
	label = strings.TrimSpace(label)
	if label == "" {
		return Tree{}, refusal.NameRequired(operation)
	}
	stored.Style.Label = label
	stored.Rev++
	renamed = t.clone()
	renamed.folders[id] = stored
	return renamed, nil
}

type Update struct {
	Rev       uint64
	Parent    string
	Path      string
	Style     style.Style
	State     folder.State
	ForThread thread.ID
}
