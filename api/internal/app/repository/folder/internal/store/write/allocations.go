package write

import (
	"context"
	"database/sql"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
)

const insertAllocation = "INSERT OR IGNORE INTO allocations (space, path, extension) VALUES (?, ?, ?)"

func WriteAllocations(
	ctx context.Context,
	conn *sql.Tx,
	before ledger.Aggregate,
	after ledger.Aggregate,
) error {
	for _, record := range after.Allocations {
		if slices.Contains(before.Allocations, record) {
			continue
		}
		if err := exec(ctx, conn, insertAllocation, record.Space, record.Path, record.Extension); err != nil {
			return err
		}
	}
	return nil
}
