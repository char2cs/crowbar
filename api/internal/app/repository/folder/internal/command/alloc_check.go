package command

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

func Allocated(
	current *store.Aggregate,
	extension string,
	path string,
) bool {
	if current == nil {
		return false
	}
	return slices.ContainsFunc(current.Allocations, func(record store.AllocationRecord) bool {
		return record.Extension == extension && record.Path == path
	})
}
