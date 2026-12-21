package handoffscan

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	chatpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacymove"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func MoveRecords(
	ctx context.Context,
	src handoffrecord.Ledger,
	owners handoffrecord.Owners,
	chats []chatpkg.Chat,
) (
	records []handoffrecord.Record,
	err error,
) {
	for _, chat := range chats {
		key, ok := owners.Key(chat.Workspace)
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
		records = append(records, handoffrecord.Record{
			Key:    handoffrecord.MovePrefix + key + "/" + chat.ID,
			Value:  handoffrecord.Move{ThreadID: chat.ID, Target: move.Branch, Base: move.Base},
			Counts: migrate.Counts{handoffrecord.Moves: 1},
		})
	}
	return records, nil
}

func handoffPendingMove(
	rows []ledger.Row,
) (
	pending legacymove.Move,
	found bool,
) {
	return legacymove.Pending(
		rows,
		decodeHandoffMove,
		func(move legacymove.Move) string { return move.Phase },
		func(move legacymove.Move) string { return move.RequestID },
	)
}

func decodeHandoffMove(
	body []byte,
) (
	move legacymove.Move,
	ok bool,
) {
	return move, json.Unmarshal(body, &move) == nil
}

func handoffStartsFolder(
	move legacymove.Move,
) (
	is bool,
) {
	return move.BranchOut && move.To == ""
}
