package migration

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const (
	handoffMoveRequested = "requested"
	handoffMoveApplying  = "applying"
)

func handoffMoveRecords(
	ctx context.Context,
	src HandoffLedger,
	owners handoffOwners,
	chats []LegacyChat,
) (
	records []handoffRecord,
	err error,
) {
	for _, chat := range chats {
		key, ok := owners.key(chat.Workspace)
		if !ok {
			continue
		}
		rows, err := src.Rows(ctx, chat.ID)
		if err != nil {
			return nil, fmt.Errorf("handoff: ledger of chat %s: %w", chat.ID, err)
		}
		move, pending := handoffPendingMove(rows)
		if !pending || !handoffStartsFolder(move) {
			continue
		}
		records = append(records, handoffRecord{
			Key:    handoffMovePrefix + key + "/" + chat.ID,
			Value:  HandoffMove{ThreadID: chat.ID, Target: move.Branch, Base: move.Base},
			Counts: migrate.Counts{handoffMoves: 1},
		})
	}
	return records, nil
}

func handoffPendingMove(
	rows []ledger.Row,
) (
	pending handoffLegacyMove,
	found bool,
) {
	for _, row := range rows {
		if row.Kind != ledger.KindMove {
			continue
		}
		var move handoffLegacyMove
		if json.Unmarshal(row.Body, &move) != nil {
			continue
		}
		if handoffMoveOpen(move.Phase) {
			pending, found = move, true
			continue
		}
		if found && pending.RequestID == move.RequestID {
			pending, found = handoffLegacyMove{}, false
		}
	}
	return pending, found
}

func handoffMoveOpen(
	phase string,
) (
	open bool,
) {
	return phase == handoffMoveRequested || phase == handoffMoveApplying
}

func handoffStartsFolder(
	move handoffLegacyMove,
) (
	is bool,
) {
	return move.BranchOut && move.To == ""
}
