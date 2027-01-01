package ledger

import (
	"context"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

const (
	busyAmong = `SELECT c.value FROM json_each(?) AS c
		LEFT JOIN chat_ledger_heads AS h ON h.chat_id = c.value
		WHERE h.open = 1 OR (h.chat_id IS NULL AND EXISTS (SELECT 1 FROM chat_ledger WHERE chat_id = c.value))`
	exchangesAmong = `SELECT l.chat_id, l.seq, l.kind, l.turn_id, l.scope, l.at, l.body FROM json_each(?) AS c
		CROSS JOIN chat_ledger AS l INDEXED BY chat_ledger_by_turn
		ON l.chat_id = c.value AND l.turn_id IN ('', (
			SELECT turn_id FROM chat_ledger
			WHERE chat_id = c.value AND kind = ? AND scope = '' ORDER BY seq DESC LIMIT 1))
		ORDER BY l.chat_id, l.seq`
)

type summaries struct {
	db    *gorm.DB
	chats *writer
}

func (s summaries) Summaries(
	ctx context.Context,
	chatIDs []string,
) (
	found map[string]ledger.Summary,
	err error,
) {
	busy, err := s.busy(ctx, chatIDs)
	if err != nil {
		return nil, err
	}
	found, err = s.idle(ctx, chatIDs, busy)
	if err != nil {
		return nil, err
	}
	for id := range busy {
		if found[id], err = s.chats.Summary(ctx, id); err != nil {
			return nil, err
		}
	}
	return found, nil
}

func (s summaries) busy(
	ctx context.Context,
	chatIDs []string,
) (
	busy map[string]struct{},
	err error,
) {
	asked, err := json.Marshal(chatIDs)
	if err != nil {
		return nil, fmt.Errorf("ledger: summaries: %w", err)
	}
	var ids []string
	if err = s.db.WithContext(ctx).Raw(busyAmong, string(asked)).Scan(&ids).Error; err != nil {
		return nil, fmt.Errorf("ledger: summaries: busy chats: %w", err)
	}
	busy = make(map[string]struct{}, len(ids))
	for _, id := range ids {
		busy[id] = struct{}{}
	}
	return busy, nil
}

func (s summaries) idle(
	ctx context.Context,
	chatIDs []string,
	busy map[string]struct{},
) (
	found map[string]ledger.Summary,
	err error,
) {
	idle := make([]string, 0, len(chatIDs))
	for _, id := range chatIDs {
		if _, works := busy[id]; !works {
			idle = append(idle, id)
		}
	}
	asked, err := json.Marshal(idle)
	if err != nil {
		return nil, fmt.Errorf("ledger: summaries: %w", err)
	}
	rows, err := s.chats.reads.rows(ctx, "summaries", exchangesAmong, string(asked), string(ledgerrow.KindTurnStarted))
	if err != nil {
		return nil, err
	}
	byChat := make(map[string][]ledgerrow.Row, len(idle))
	for _, r := range rows {
		byChat[r.ChatID] = append(byChat[r.ChatID], r)
	}
	found = make(map[string]ledger.Summary, len(chatIDs))
	for _, id := range idle {
		found[id] = ledger.Fold(id, byChat[id]).Summary()
	}
	return found, nil
}
