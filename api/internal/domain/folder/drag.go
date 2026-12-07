package folder

func (t Tree) checkDrag(
	moved Folder,
	parent string,
	operation string,
) error {
	if moved.owner.IsUser() {
		return t.checkUserDrag(moved, parent, operation)
	}
	return t.checkOwnedDrag(moved, parent, operation)
}

func (t Tree) checkUserDrag(
	moved Folder,
	parent string,
	operation string,
) error {
	before, _ := t.nearestOwned(moved.Parent)
	after, _ := t.nearestOwned(parent)
	if before.ID != after.ID {
		return crossOwner(operation)
	}
	return nil
}

func (t Tree) checkOwnedDrag(
	moved Folder,
	parent string,
	operation string,
) error {
	target, owned := t.nearestOwned(parent)
	_, nested := t.nearestOwned(moved.Parent)
	if !nested && owned {
		return crossOwner(operation)
	}
	if nested && !t.sameOwnedTree(moved, target, parent) {
		return crossOwner(operation)
	}
	return nil
}

func (t Tree) sameOwnedTree(
	moved Folder,
	target Folder,
	parent string,
) bool {
	if target.ID == "" || target.owner != moved.owner {
		return false
	}
	return target.ID == parent || t.ownedRoot(target).ID == t.ownedRoot(moved).ID
}

func (t Tree) nearestOwned(
	from string,
) (
	nearest Folder,
	found bool,
) {
	id := from
	for range len(t.folders) + 1 {
		stored, known := t.folders[id]
		if !known {
			return Folder{}, false
		}
		if !stored.owner.IsUser() {
			return stored, true
		}
		id = stored.Parent
	}
	return Folder{}, false
}

func (t Tree) ownedRoot(
	owned Folder,
) (
	root Folder,
) {
	root = owned
	for range len(t.folders) + 1 {
		above, found := t.nearestOwned(root.Parent)
		if !found {
			return root
		}
		root = above
	}
	return root
}
