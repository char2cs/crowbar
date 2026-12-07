package folder

func (t Tree) Detach(
	id string,
) (
	detached Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "detach folder " + id
	if !found {
		return Tree{}, missing(operation)
	}
	if stored.State.Kind != StateReady {
		return Tree{}, notReady(operation)
	}
	return t.withDetached(stored), nil
}

func (t Tree) DetachOwnedBy(
	owner Owner,
) (
	detached Tree,
	err error,
) {
	if owner.IsUser() {
		return Tree{}, ownerOnly("detach folders of " + owner.String())
	}
	detached = t.clone()
	for id, stored := range t.folders {
		if stored.owner == owner {
			detached.folders[id] = stored.detachedOnce()
		}
	}
	return detached, nil
}

func (t Tree) DrawnParent(
	parent string,
) string {
	if stored, found := t.folders[parent]; found && stored.Detached {
		return ""
	}
	return parent
}

func (t Tree) withDetached(
	stored Folder,
) Tree {
	detached := t.clone()
	detached.folders[stored.ID] = stored.detachedOnce()
	return detached
}

func (f Folder) detachedOnce() Folder {
	if f.Detached {
		return f
	}
	f.Detached = true
	f.Rev++
	return f
}
