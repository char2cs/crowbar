package folder

import "github.com/char2cs/crowbar/api/internal/domain"

func (t Tree) RemoveFolder(
	id string,
	working Working,
) (
	removed Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "remove folder " + id
	if !found {
		return Tree{}, missing(operation)
	}
	if err = t.refuseWorking(Row{Kind: RowFolder, ID: id}, working, operation); err != nil {
		return Tree{}, err
	}
	level := t.Children(stored.Parent)
	children := t.Children(id)
	removed = t.clone()
	delete(removed.folders, id)
	removed.adopt(id, stored.Parent)
	removed.number(promoted(level, children, id))
	return removed.revised(t), nil
}

func (t Tree) RemoveThread(
	id domain.ThreadID,
	working Working,
) (
	removed Tree,
	gone []domain.ThreadID,
	err error,
) {
	stored, found := t.threads[id]
	operation := "remove thread " + id.String()
	if !found {
		return Tree{}, nil, missing(operation)
	}
	row := Row{Kind: RowThread, ID: id.String()}
	if err = t.refuseWorking(row, working, operation); err != nil {
		return Tree{}, nil, err
	}
	removed = t.clone()
	for _, member := range t.subtreeOf(row) {
		delete(removed.threads, domain.ThreadID(member.ID))
		gone = append(gone, domain.ThreadID(member.ID))
	}
	removed.renumber(stored.Parent())
	return removed.revised(t), gone, nil
}

func (t Tree) adopt(
	from string,
	to string,
) {
	for id, stored := range t.folders {
		if stored.Parent == from {
			stored.Parent = to
			t.folders[id] = stored
		}
	}
	for id, placed := range t.threads {
		if placed.Folder == from {
			placed.Folder = to
			t.threads[id] = placed
		}
	}
}

func promoted(
	level []Row,
	children []Row,
	removed string,
) (
	ordered []Row,
) {
	for _, sibling := range level {
		if sibling.ID == removed {
			ordered = append(ordered, children...)
			continue
		}
		ordered = append(ordered, sibling)
	}
	return ordered
}
