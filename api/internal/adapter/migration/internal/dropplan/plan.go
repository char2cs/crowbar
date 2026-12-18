package dropplan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/count"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyoperation"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func PlanDrop(
	legacy []legacyoperation.Operation,
) (
	items []Item,
) {
	items = make([]Item, 0, len(legacy))
	for _, row := range legacy {
		items = append(items, dropItemOf(row))
	}
	return items
}

func dropItemOf(
	row legacyoperation.Operation,
) (
	item Item,
) {
	key := count.DropOperationKeyPrefix + row.ID
	if row.State != legacyoperation.Failed || row.Dismissed {
		return Item{Key: key, Counts: migrate.Counts{count.DroppedOperations: 1}}
	}
	op := carriedOperation(row)
	return Item{Key: key, Counts: migrate.Counts{count.CarriedOperations: 1}, Op: &op}
}
