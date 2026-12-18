package ownership

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
)

func resolveOwningChat(
	rows []chat.Record,
) (
	owner chat.Record,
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
	a chat.Record,
	b chat.Record,
) (
	before bool,
) {
	if order := a.CreatedAt.Compare(b.CreatedAt); order != 0 {
		return order < 0
	}
	return a.ID < b.ID
}
