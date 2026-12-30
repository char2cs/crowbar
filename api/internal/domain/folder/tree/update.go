package tree

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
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
	previousParent := stored.Parent
	stored = updatedBy(stored, update)
	updated = t.clone()
	updated.folders[id] = stored
	if previousParent != update.Parent {
		updated.arrange(row.Row{Kind: row.Folder, ID: id}, update.Parent, t.NewRowIndex(update.Parent))
	}
	return updated.revised(t), nil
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
	if err := refuseRemoving(stored, operation); err != nil {
		return err
	}
	if err := t.checkFolderParent(update.Parent, operation); err != nil {
		return err
	}
	if t.inside(stored.ID, update.Parent) {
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
	return renamed, nil
}

func (t Tree) SetOptions(
	id string,
	options option.Options,
) (
	updated Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "set options of folder " + id
	if !found {
		return Tree{}, row.Missing(operation)
	}
	if err = checkOptions(options, operation); err != nil {
		return Tree{}, err
	}
	if stored.Options == options {
		return t, nil
	}
	stored.Options = options
	stored.Rev++
	updated = t.clone()
	updated.folders[id] = stored
	return updated, nil
}

func checkOptions(
	options option.Options,
	operation string,
) error {
	if !options.Attention.Known() {
		return row.Invalid(operation, "unknown attention "+string(options.Attention))
	}
	namesHalfAFlow := (options.Flow.Extension == "") != (options.Flow.ID == "")
	if namesHalfAFlow {
		return row.Invalid(operation, "a flow needs its extension and its id")
	}
	return nil
}

type Update struct {
	Rev       uint64
	Parent    string
	Path      string
	Style     style.Style
	State     folder.State
	ForThread thread.ID
}
