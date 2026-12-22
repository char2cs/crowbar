package handoffscan

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/movestate"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func MoveRecords(
	ctx context.Context,
	src handoffrecord.Ledger,
	owners handoffrecord.Owners,
	chats []tree.Chat,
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
			Counts: migratetally.Counts{handoffrecord.Moves: 1},
		})
	}
	return records, nil
}

func handoffPendingMove(
	rows []row.Row,
) (
	pending movestate.Move,
	found bool,
) {
	return movestate.Pending(
		rows,
		decodeHandoffMove,
		func(move movestate.Move) string { return move.Phase },
		func(move movestate.Move) string { return move.RequestID },
	)
}

func decodeHandoffMove(
	body []byte,
) (
	move movestate.Move,
	ok bool,
) {
	return move, json.Unmarshal(body, &move) == nil
}

func handoffStartsFolder(
	move movestate.Move,
) (
	is bool,
) {
	return move.BranchOut && move.To == ""
}
