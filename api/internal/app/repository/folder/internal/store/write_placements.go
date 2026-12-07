package store

import (
	"context"
	"database/sql"
)

const (
	upsertPlacement = `INSERT OR REPLACE INTO placements (thread, space, folder, parent_thread, ord)
		VALUES (?, ?, ?, ?, ?)`
	deletePlacement = "DELETE FROM placements WHERE thread = ?"
)

func writePlacements(
	ctx context.Context,
	conn *sql.Tx,
	before Aggregate,
	after Aggregate,
) error {
	previous := make(map[string]PlacementRecord, len(before.Threads))
	for _, record := range before.Threads {
		previous[record.Thread] = record
	}
	kept := make(map[string]struct{}, len(after.Threads))
	for _, record := range after.Threads {
		kept[record.Thread] = struct{}{}
		if was, known := previous[record.Thread]; known && was == record {
			continue
		}
		err := exec(ctx, conn, upsertPlacement,
			record.Thread, record.Space, record.Folder, record.ParentThread, record.Order)
		if err != nil {
			return err
		}
	}
	for thread := range previous {
		if _, stays := kept[thread]; stays {
			continue
		}
		if err := exec(ctx, conn, deletePlacement, thread); err != nil {
			return err
		}
	}
	return nil
}
