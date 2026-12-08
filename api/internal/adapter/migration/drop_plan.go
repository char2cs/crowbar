package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func planDrop(
	legacy []domain.Operation,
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
	row domain.Operation,
) (
	item dropItem,
) {
	key := dropOperationKeyPrefix + row.ID
	if row.State != domain.OpFailed || row.Dismissed {
		return dropItem{key: key, counts: migrate.Counts{countDroppedOperations: 1}}
	}
	op := carriedOperation(row)
	return dropItem{key: key, counts: migrate.Counts{countCarriedOperations: 1}, op: &op}
}
