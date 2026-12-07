package store

import (
	"context"
	"database/sql"
	"slices"
)

const insertAllocation = "INSERT OR IGNORE INTO allocations (space, path, extension) VALUES (?, ?, ?)"

func writeAllocations(
	ctx context.Context,
	conn *sql.Tx,
	before Aggregate,
	after Aggregate,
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
