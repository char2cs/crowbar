package folder

import "github.com/char2cs/crowbar/api/internal/domain"

func (t Tree) MoveFolder(
	id string,
	parent string,
	index int,
	working Working,
) (
	moved Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "move folder " + id + " under " + parent
	if !found {
		return Tree{}, missing(operation)
	}
	if err = t.checkFolderMove(stored, parent, working, operation); err != nil {
		return Tree{}, err
	}
	previousParent := stored.Parent
	stored.Parent = parent
	moved = t.clone()
	moved.folders[id] = stored
	moved.renumber(previousParent)
	moved.arrange(Row{Kind: RowFolder, ID: id}, parent, index)
	return moved.revised(t), nil
}

func (t Tree) MoveThread(
	id domain.ThreadID,
	to Placement,
	index int,
	working Working,
) (
	moved Tree,
	err error,
) {
	stored, found := t.threads[id]
	operation := "move thread " + id.String() + " under " + to.Parent()
	if !found {
		return Tree{}, missing(operation)
	}
	if err = t.checkThreadMove(id, to, working, operation); err != nil {
		return Tree{}, err
	}
	moved = t.clone()
	moved.threads[id] = to
	moved.renumber(stored.Parent())
	moved.arrange(Row{Kind: RowThread, ID: id.String()}, to.Parent(), index)
	return moved.revised(t), nil
}

func (t Tree) checkFolderMove(
	stored Folder,
	parent string,
	working Working,
	operation string,
) error {
	if err := t.checkFolderParent(parent, operation); err != nil {
		return err
	}
	if t.inside(stored.ID, parent) {
		return cycle(operation)
	}
	if err := t.refuseWorking(Row{Kind: RowFolder, ID: stored.ID}, working, operation); err != nil {
		return err
	}
	return t.checkDrag(stored, parent, operation)
}

func (t Tree) checkThreadMove(
	id domain.ThreadID,
	to Placement,
	working Working,
	operation string,
) error {
	if err := t.checkThreadParents(to, operation); err != nil {
		return err
	}
	if to.ParentThread != "" && t.inside(id.String(), to.ParentThread.String()) {
		return cycle(operation)
	}
	return t.refuseWorking(Row{Kind: RowThread, ID: id.String()}, working, operation)
}
