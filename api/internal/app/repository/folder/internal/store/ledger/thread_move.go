package ledger

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"

	"github.com/char2cs/asynx/models"

	recordpkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type ThreadMove struct {
	Thread string `json:"thread"`
	From   string `json:"from"`
	To     string `json:"to"`
}

func DiffThreads(
	before Aggregate,
	after Aggregate,
) (
	moves []ThreadMove,
) {
	previous := threadsByID(before)
	for _, record := range after.Threads {
		was, known := previous[record.Thread]
		if known && was.Folder != record.Folder {
			moves = append(moves, ThreadMove{Thread: record.Thread, From: was.Folder, To: record.Folder})
		}
	}
	return moves
}

func AppendThreadMoves(
	ctx context.Context,
	tx models.Tx,
	space string,
	version int64,
	moves []ThreadMove,
) error {
	for _, move := range moves {
		err := appendFact(ctx, tx, version, journal.Envelope{Name: event.ThreadMoved, Target: move.Thread, Space: &space}, move)
		if err != nil {
			return fmt.Errorf("thread %s: %w", move.Thread, err)
		}
	}
	return nil
}

func threadsByID(
	a Aggregate,
) (
	byID map[string]recordpkg.PlacementRecord,
) {
	byID = make(map[string]recordpkg.PlacementRecord, len(a.Threads))
	for _, record := range a.Threads {
		byID[record.Thread] = record
	}
	return byID
}
