package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func planDrop(
	legacy []legacyOperation,
) (
	items []dropItem,
) {
	items = make([]dropItem, 0, len(legacy))
	for _, row := range legacy {
		items = append(items, dropItemOf(row))
	}
	return items
}

func dropItemOf(
	row legacyOperation,
) (
	item dropItem,
) {
	key := dropOperationKeyPrefix + row.ID
	if row.State != legacyOpFailed || row.Dismissed {
		return dropItem{key: key, counts: migrate.Counts{countDroppedOperations: 1}}
	}
	op := carriedOperation(row)
	return dropItem{key: key, counts: migrate.Counts{countCarriedOperations: 1}, op: &op}
}
