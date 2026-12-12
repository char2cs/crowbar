package folder

func (t Tree) OwnedBy(
	owner Owner,
) (
	owned []Folder,
) {
	for _, candidate := range t.Folders() {
		if candidate.Owner() == owner {
			owned = append(owned, candidate)
		}
	}
	return owned
}

func (t Tree) Owned(
	owner Owner,
	key Key,
) (
	stored Folder,
	found bool,
) {
	for _, candidate := range t.OwnedBy(owner) {
		if Key(candidate.OwnerKey) == key {
			return candidate, true
		}
	}
	return Folder{}, false
}
