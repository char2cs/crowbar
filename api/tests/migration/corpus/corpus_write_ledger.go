package corpus

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/database"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersession "github.com/char2cs/crowbar/api/internal/domain/ledger/session"

	"gorm.io/gorm"
)

func ledgerTables() []string {
	return []string{
		`CREATE TABLE chat_ledger (
		chat_id TEXT NOT NULL, seq INTEGER NOT NULL, kind TEXT NOT NULL,
		turn_id TEXT NOT NULL DEFAULT '', scope TEXT NOT NULL DEFAULT '',
		at INTEGER NOT NULL,
		body BLOB NOT NULL,
		PRIMARY KEY (chat_id, seq)) WITHOUT ROWID`,
		`CREATE INDEX chat_ledger_by_turn ON chat_ledger (chat_id, turn_id, seq)`,
		`CREATE TABLE chat_ledger_heads (
		chat_id TEXT PRIMARY KEY, last_seq INTEGER NOT NULL, open INTEGER NOT NULL)`,
		`CREATE TABLE chat_ledger_sessions (
		provider TEXT NOT NULL, session_id TEXT NOT NULL, chat_id TEXT NOT NULL,
		PRIMARY KEY (provider, session_id)) WITHOUT ROWID`,
		`CREATE TABLE chat_ledger_relays (
		relay_id TEXT PRIMARY KEY, chat_id TEXT NOT NULL) WITHOUT ROWID`,
		`CREATE INDEX chat_ledger_relays_by_chat ON chat_ledger_relays (chat_id)`,
		`CREATE TABLE ledger_dead_letters (
		id INTEGER PRIMARY KEY AUTOINCREMENT, at INTEGER NOT NULL, chat_id TEXT NOT NULL DEFAULT '',
		runner_id TEXT NOT NULL, provider TEXT NOT NULL, event TEXT NOT NULL, reason TEXT NOT NULL,
		payload BLOB NOT NULL, truncated INTEGER NOT NULL)`,
	}
}

func writeCorpusLedger(
	ctx context.Context,
	path string,
	world draft.World,
) error {
	loaded, err := ledgerRowsOf(world)
	if err != nil {
		return err
	}
	return database.Write(ctx, path, loaded.insertInto)
}

func ledgerRowsOf(
	world draft.World,
) (
	loaded corpusLedgerRows,
	err error,
) {
	for _, chatID := range slices.Sorted(maps.Keys(world.Ledger)) {
		if err = loaded.addChat(chatID, world.Ledger[chatID]); err != nil {
			return corpusLedgerRows{}, err
		}
	}
	return loaded, nil
}

func (r *corpusLedgerRows) addChat(
	chatID string,
	chatRows []ledgerrow.Row,
) error {
	r.heads = append(r.heads, []any{chatID, len(chatRows), 0})
	for _, row := range chatRows {
		r.rows = append(r.rows, []any{row.ChatID, row.Seq, string(row.Kind), row.TurnID, row.Scope, row.At.UnixMicro(), []byte(row.Body)})
		if err := r.addSession(chatID, row); err != nil {
			return err
		}
	}
	return nil
}

func (r *corpusLedgerRows) addSession(
	chatID string,
	row ledgerrow.Row,
) error {
	if row.Kind != ledgerrow.KindSessionBound {
		return nil
	}
	bound, err := ledgerrow.DecodeBody[ledgersession.Bound](row)
	if err != nil {
		return fmt.Errorf("corpus: ledger session %s: %w", chatID, err)
	}
	r.sessions = append(r.sessions, []any{bound.Provider, bound.SessionID, chatID})
	if bound.RelayID != "" {
		r.relays = append(r.relays, []any{bound.RelayID, chatID})
	}
	return nil
}

func (r corpusLedgerRows) insertInto(
	db *gorm.DB,
) error {
	if err := database.Exec(db, ledgerTables()); err != nil {
		return err
	}
	if err := database.Insert(db, "chat_ledger", "chat_id, seq, kind, turn_id, scope, at, body", r.rows); err != nil {
		return err
	}
	if err := database.Insert(db, "chat_ledger_heads", "chat_id, last_seq, open", r.heads); err != nil {
		return err
	}
	if err := database.Insert(db, "chat_ledger_sessions", "provider, session_id, chat_id", r.sessions); err != nil {
		return err
	}
	return database.Insert(db, "chat_ledger_relays", "relay_id, chat_id", r.relays)
}
