package write

import (
	"context"
	"database/sql"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	recordpkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

const (
	upsertPlacement = `INSERT OR REPLACE INTO placements (thread, space, folder, parent_thread, ord)
		VALUES (?, ?, ?, ?, ?)`
	deletePlacement = "DELETE FROM placements WHERE thread = ?"

	placementColumns = 5
	placementBatch   = 100
)

func Placements(
	ctx context.Context,
	conn *sql.Tx,
	before ledger.Aggregate,
	after ledger.Aggregate,
) error {
	previous := make(map[string]recordpkg.PlacementRecord, len(before.Threads))
	for _, record := range before.Threads {
		previous[record.Thread] = record
	}
	kept := make(map[string]struct{}, len(after.Threads))
	changed := make([]recordpkg.PlacementRecord, 0, len(after.Threads))
	for _, record := range after.Threads {
		kept[record.Thread] = struct{}{}
		if was, known := previous[record.Thread]; known && was == record {
			continue
		}
		changed = append(changed, record)
	}
	for batch := range slices.Chunk(changed, placementBatch) {
		if err := upsertAll(ctx, conn, batch); err != nil {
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

func upsertAll(
	ctx context.Context,
	conn *sql.Tx,
	records []recordpkg.PlacementRecord,
) error {
	args := make([]any, 0, len(records)*placementColumns)
	for _, record := range records {
		args = append(args, record.Thread, record.Space, record.Folder, record.ParentThread, record.Order)
	}
	return exec(ctx, conn, upsertPlacement+strings.Repeat(", (?, ?, ?, ?, ?)", len(records)-1), args...)
}
