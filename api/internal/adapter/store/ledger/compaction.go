package ledger

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func (s *Store) CompactingChats(ctx context.Context) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Raw(
		`SELECT chat_id FROM (
			SELECT chat_id, body, MAX(seq) FROM chat_ledger
			WHERE kind = ? AND instr(body, '"kind":"compaction_') > 0 GROUP BY chat_id)
		 WHERE instr(body, ?) > 0 ORDER BY chat_id`,
		string(ledger.KindMarker), `"kind":"`+ledger.MarkerCompactionStarted+`"`,
	).Scan(&ids).Error
	if err != nil {
		return nil, fmt.Errorf("ledger: compacting chats: %w", err)
	}
	return ids, nil
}
