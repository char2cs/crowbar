package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
)

const bulkyCallBytes = 64 << 10

type reader struct {
	db *gorm.DB
}

func (s *reader) Read(
	ctx context.Context,
	chatID string,
	afterSeq int64,
	limit int,
) (
	rows []ledgerrow.Row,
	err error,
) {
	if limit <= 0 {
		limit = -1
	}
	return s.rows(ctx, chatID,
		`SELECT chat_id, seq, kind, turn_id, scope, at, body FROM chat_ledger
		 WHERE chat_id = ? AND seq > ? ORDER BY seq LIMIT ?`, chatID, afterSeq, limit,
	)
}

func (s *reader) Earlier(
	ctx context.Context,
	chatID string,
	turnIDs []string,
	upto int64,
	limit int,
) (
	rows []ledgerrow.Row,
	err error,
) {
	return s.rows(ctx, chatID,
		`SELECT chat_id, seq, kind, turn_id, scope, at, body FROM chat_ledger INDEXED BY chat_ledger_by_turn
		 WHERE chat_id = ? AND turn_id IN ? AND seq <= ?
		 AND NOT (kind = ? AND length(body) > ?) ORDER BY seq DESC LIMIT ?`,
		chatID, turnIDs, upto, string(ledgerrow.KindToolCall), bulkyCallBytes, limit,
	)
}

func (s *reader) idle(
	ctx context.Context,
	chatID string,
) (
	idle bool,
	err error,
) {
	err = s.db.WithContext(ctx).Raw(
		`SELECT EXISTS (SELECT 1 FROM chat_ledger_heads WHERE chat_id = ? AND open = 0)`, chatID,
	).Scan(&idle).Error
	if err != nil {
		return false, fmt.Errorf("ledger: idle %s: %w", chatID, err)
	}
	return idle, nil
}

func (s *reader) lastExchange(
	ctx context.Context,
	chatID string,
) (
	summary ledger.Summary,
	err error,
) {
	rows, err := s.rows(ctx, chatID,
		`SELECT chat_id, seq, kind, turn_id, scope, at, body FROM chat_ledger INDEXED BY chat_ledger_by_turn
		 WHERE chat_id = ? AND turn_id IN ('', (
			SELECT turn_id FROM chat_ledger
			WHERE chat_id = ? AND kind = ? AND scope = '' ORDER BY seq DESC LIMIT 1))
		 ORDER BY seq`, chatID, chatID, string(ledgerrow.KindTurnStarted),
	)
	if err != nil {
		return ledger.Summary{}, err
	}
	return ledger.Fold(chatID, rows).Summary(), nil
}

func (s *reader) rows(
	ctx context.Context,
	chatID string,
	query string,
	args ...any,
) (
	rows []ledgerrow.Row,
	err error,
) {
	cur, err := s.db.WithContext(ctx).Raw(query, args...).Rows()
	if err != nil {
		return nil, fmt.Errorf("ledger: read %s: %w", chatID, err)
	}
	defer func() {
		if closeErr := cur.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("ledger: read %s: close: %w", chatID, closeErr)
		}
	}()
	rows, err = scanRows(cur)
	if err != nil {
		return nil, fmt.Errorf("ledger: read %s: %w", chatID, err)
	}
	return rows, nil
}

func scanRows(cur *sql.Rows) (
	rows []ledgerrow.Row,
	err error,
) {
	rows = make([]ledgerrow.Row, 0)
	for cur.Next() {
		var r record
		if err := cur.Scan(&r.ChatID, &r.Seq, &r.Kind, &r.TurnID, &r.Scope, &r.At, &r.Body); err != nil {
			return nil, fmt.Errorf("%w: %w", ledgerrow.ErrUnreadable, err)
		}
		rows = append(rows, ledgerrow.Row{
			ChatID: r.ChatID, Seq: r.Seq, Kind: ledgerrow.Kind(r.Kind), TurnID: r.TurnID,
			Scope: r.Scope, At: fromMicros(r.At), Body: r.Body,
		})
	}
	return rows, cur.Err()
}

func (s *reader) OpenChats(ctx context.Context) (
	ids []string,
	err error,
) {
	err = s.db.WithContext(ctx).Raw(
		`SELECT chat_id FROM chat_ledger_heads WHERE open = 1 ORDER BY chat_id`,
	).Scan(&ids).Error
	if err != nil {
		return nil, fmt.Errorf("ledger: open chats: %w", err)
	}
	return ids, nil
}

func (s *reader) SessionOwner(
	ctx context.Context,
	provider string,
	sessionID string,
) (
	chatID string,
	ok bool,
	err error,
) {
	var owners []string
	err = s.db.WithContext(ctx).Raw(
		`SELECT chat_id FROM chat_ledger_sessions WHERE provider = ? AND session_id = ?`, provider, sessionID,
	).Scan(&owners).Error
	if err != nil {
		return "", false, fmt.Errorf("ledger: session owner %s %s: %w", provider, sessionID, err)
	}
	if len(owners) == 0 {
		return "", false, nil
	}
	return owners[0], true, nil
}

func (s *reader) RunnerStart(
	ctx context.Context,
	runnerID string,
) (
	chatID string,
	started runner.Started,
	ok bool,
	err error,
) {
	needle, err := json.Marshal(runnerID)
	if err != nil {
		return "", runner.Started{}, false, fmt.Errorf("ledger: runner start %s: %w", runnerID, err)
	}
	var recs []record
	err = s.db.WithContext(ctx).Raw(
		`SELECT chat_id, kind, body FROM chat_ledger WHERE kind = ? AND instr(body, ?) > 0 ORDER BY seq`,
		string(ledgerrow.KindRunnerStarted), `"runnerId":`+string(needle),
	).Scan(&recs).Error
	if err != nil {
		return "", runner.Started{}, false, fmt.Errorf("ledger: runner start %s: %w", runnerID, err)
	}
	for _, r := range recs {
		body, err := ledgerrow.DecodeBody[runner.Started](ledgerrow.Row{Kind: ledgerrow.Kind(r.Kind), Body: r.Body})
		if err == nil && body.RunnerID == runnerID {
			return r.ChatID, body, true, nil
		}
	}
	return "", runner.Started{}, false, nil
}

func fromMicros(us int64) time.Time { return time.UnixMicro(us).UTC() }

func (s *reader) CompactingChats(ctx context.Context) (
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
