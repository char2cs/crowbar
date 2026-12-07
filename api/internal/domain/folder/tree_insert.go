package folder

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (t Tree) InsertFolder(
	folder Folder,
	index int,
) (
	inserted Tree,
	err error,
) {
	operation := "insert folder " + folder.ID
	if err = t.checkNewFolder(folder, operation); err != nil {
		return Tree{}, err
	}
	folder.Rev = firstRev
	if folder.owner.IsUser() {
		folder.Style.Label = strings.TrimSpace(folder.Style.Label)
	}
	inserted = t.clone()
	inserted.folders[folder.ID] = folder
	inserted.arrange(Row{Kind: RowFolder, ID: folder.ID}, folder.Parent, index)
	return inserted.revised(t), nil
}

func (t Tree) InsertThread(
	id domain.ThreadID,
	at Placement,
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
	inserted.arrange(Row{Kind: RowThread, ID: id.String()}, at.Parent(), index)
	return inserted.revised(t), nil
}

func (t Tree) checkNewFolder(
	folder Folder,
	operation string,
) error {
	if folder.ID == "" {
		return invalid(operation, "a folder needs an id")
	}
	if folder.Space != t.space {
		return invalid(operation, "a folder stays in its own Space")
	}
	if t.holds(folder.ID) {
		return exists(operation)
	}
	if t.ownsKey(folder) {
		return keyTaken(operation)
	}
	if err := checkStyle(folder, operation); err != nil {
		return err
	}
	return t.checkFolderParent(folder.Parent, operation)
}

func checkStyle(
	folder Folder,
	operation string,
) error {
	if folder.owner.IsUser() && strings.TrimSpace(folder.Style.Label) == "" {
		return nameRequired(operation)
	}
	return folder.Style.check(operation)
}

func (t Tree) checkNewThread(
	id domain.ThreadID,
	at Placement,
	operation string,
) error {
	if id == "" {
		return invalid(operation, "a thread needs an id")
	}
	if t.holds(id.String()) {
		return exists(operation)
	}
	return t.checkThreadParents(at, operation)
}

func (t Tree) checkThreadParents(
	at Placement,
	operation string,
) error {
	if err := t.checkFolderParent(at.Folder, operation); err != nil {
		return err
	}
	if at.ParentThread == "" {
		return nil
	}
	if _, found := t.threads[at.ParentThread]; !found {
		return missing(operation)
	}
	return nil
}

func (t Tree) checkFolderParent(
	parent string,
	operation string,
) error {
	if parent == "" {
		return nil
	}
	if _, found := t.folders[parent]; found {
		return nil
	}
	if _, found := t.threads[domain.ThreadID(parent)]; found {
		return notContainer(operation)
	}
	return missing(operation)
}

func (t Tree) holds(
	id string,
) bool {
	_, folder := t.folders[id]
	_, thread := t.threads[domain.ThreadID(id)]
	return folder || thread
}

func (t Tree) ownsKey(
	folder Folder,
) bool {
	if folder.OwnerKey == "" {
		return false
	}
	for _, stored := range t.folders {
		if stored.owner == folder.owner && stored.OwnerKey == folder.OwnerKey {
			return true
		}
	}
	return false
}
