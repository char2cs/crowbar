package command

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	storerecord "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

func Allocated(
	current *ledger.Aggregate,
	extension string,
	path string,
) bool {
	if current == nil {
		return false
	}
	return slices.ContainsFunc(current.Allocations, func(record storerecord.AllocationRecord) bool {
		return record.Extension == extension && record.Path == path
	})
}
