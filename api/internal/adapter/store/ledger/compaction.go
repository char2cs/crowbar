package ledger

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func (s *Store) CompactingChats(ctx context.Context) (
	ids []string,
	err error,
) {
	err = s.db.WithContext(ctx).Raw(
		`SELECT chat_id FROM (
			SELECT chat_id, body, MAX(seq) FROM chat_ledger
			WHERE kind = ? AND instr(body, '"kind":"compaction_') > 0 GROUP BY chat_id)
		 WHERE instr(body, ?) > 0 ORDER BY chat_id`,
		string(ledgerrow.KindMarker), `"kind":"`+marker.CompactionStarted+`"`,
	).Scan(&ids).Error
	if err != nil {
		return nil, fmt.Errorf("ledger: compacting chats: %w", err)
	}
	return ids, nil
}
