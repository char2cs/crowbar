package dropplan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/entitycount"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/operation"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func Drop(
	legacy []operation.Operation,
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
	row operation.Operation,
) (
	item Item,
) {
	key := entitycount.DropOperationKeyPrefix + row.ID
	if row.State != operation.Failed || row.Dismissed {
		return Item{Key: key, Counts: migratetally.Counts{entitycount.DroppedOperations: 1}}
	}
	op := carriedOperation(row)
	return Item{Key: key, Counts: migratetally.Counts{entitycount.CarriedOperations: 1}, Op: &op}
}
