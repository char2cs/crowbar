package ledger

import (
	"context"
	"fmt"

	"github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"

	recordpkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

func DiffPlacements(
	before Aggregate,
	after Aggregate,
) (
	shifted []recordpkg.PlacementRecord,
) {
	previous := threadsByID(before)
	for _, record := range after.Threads {
		was, known := previous[record.Thread]
		stayed := known && was.Folder == record.Folder
		if stayed && was != record {
			shifted = append(shifted, record)
		}
	}
	return shifted
}

func AppendThreadPlacements(
	ctx context.Context,
	tx models.Tx,
	space string,
	version int64,
	shifted []recordpkg.PlacementRecord,
) error {
	encoded := make([][]byte, 0, len(shifted))
	for _, record := range shifted {
		head := journal.Envelope{Name: event.ThreadPlaced, Target: record.Thread, Space: &space}
		body := placementPayload{
			Thread: record.Thread,
			Folder: record.Folder,
			Parent: record.ParentThread,
			Order:  record.Order,
		}
		fact, err := encodeFact(version, head, body)
		if err != nil {
			return fmt.Errorf("thread %s: %w", record.Thread, err)
		}
		encoded = append(encoded, fact)
	}
	if err := outbox.AppendAll(ctx, tx, encoded); err != nil {
		return fmt.Errorf("%d thread placements: %w", len(encoded), err)
	}
	return nil
}
