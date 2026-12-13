package migration

func resolveOwningChat(
	rows []legacyChatRecord,
) (
	owner legacyChatRecord,
	found bool,
) {
	for _, row := range rows {
		if !row.IsWorkspaceOwner {
			continue
		}
		if !found || createdBefore(row, owner) {
			owner, found = row, true
		}
	}
	return owner, found
}

func createdBefore(
	a legacyChatRecord,
	b legacyChatRecord,
) (
	before bool,
) {
	if order := a.CreatedAt.Compare(b.CreatedAt); order != 0 {
		return order < 0
	}
	return a.ID < b.ID
}
