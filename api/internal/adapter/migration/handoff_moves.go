package migration

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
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
		state, err := src.State(ctx, chat.ID)
		if err != nil {
			return nil, fmt.Errorf("handoff: ledger of chat %s: %w", chat.ID, err)
		}
		move, pending := state.PendingMove()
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

func handoffStartsFolder(
	move ledger.Move,
) (
	is bool,
) {
	return move.BranchOut && move.To == ""
}
