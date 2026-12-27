package ledger

import (
	"bytes"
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
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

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

func (s *reader) BlobRefs(
	ctx context.Context,
	chatID string,
) (
	refs []string,
	err error,
) {
	rows, err := s.Read(ctx, chatID, 0, 0)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		refs = append(refs, toolCallRefs(r)...)
	}
	return refs, nil
}

func toolCallRefs(r ledgerrow.Row) (refs []string) {
	if r.Kind != ledgerrow.KindToolCall {
		return nil
	}
	body, err := ledgerrow.DecodeBody[tool.Call](r)
	if err != nil {
		return nil
	}
	for _, ref := range []string{body.InputRef, body.ResultRef} {
		if ref != "" {
			refs = append(refs, ref)
		}
	}
	return refs
}

func (s *reader) RefsInUse(
	ctx context.Context,
	refs []string,
) (
	inUse map[string]bool,
	err error,
) {
	inUse = make(map[string]bool, len(refs))
	if len(refs) == 0 {
		return inUse, nil
	}
	cur, err := s.db.WithContext(ctx).Raw(
		`SELECT body FROM chat_ledger WHERE kind = ?`, string(ledgerrow.KindToolCall),
	).Rows()
	if err != nil {
		return nil, fmt.Errorf("ledger: refs in use: %w", err)
	}
	defer func() {
		if closeErr := cur.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("ledger: refs in use: close: %w", closeErr)
		}
	}()
	want := wanted(refs)
	for cur.Next() {
		if ctx.Err() != nil {
			return inUse, fmt.Errorf("ledger: refs in use: %w", ctx.Err())
		}
		for _, ref := range usedRefs(cur, want) {
			inUse[ref] = true
		}
	}
	if err := cur.Err(); err != nil {
		return nil, fmt.Errorf("ledger: refs in use: %w", err)
	}
	return inUse, nil
}

func wanted(refs []string) (want map[string]struct{}) {
	want = make(map[string]struct{}, len(refs))
	for _, ref := range refs {
		if ref != "" {
			want[ref] = struct{}{}
		}
	}
	return want
}

func usedRefs(
	cur *sql.Rows,
	want map[string]struct{},
) (used []string) {
	var body []byte
	if err := cur.Scan(&body); err != nil {
		return nil
	}
	tc, err := ledgerrow.DecodeBody[tool.Call](ledgerrow.Row{Kind: ledgerrow.KindToolCall, Body: body})
	if err != nil {
		return namedIn(body, want)
	}
	for _, ref := range []string{tc.InputRef, tc.ResultRef} {
		if _, ok := want[ref]; ok {
			used = append(used, ref)
		}
	}
	return used
}

func namedIn(
	body []byte,
	want map[string]struct{},
) (
	named []string,
) {
	for ref := range want {
		if bytes.Contains(body, []byte(ref)) {
			named = append(named, ref)
		}
	}
	return named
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
