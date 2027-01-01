package ledger

import (
	"container/list"
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/ledger/internal/index"
	"github.com/char2cs/crowbar/api/internal/adapter/store/ledger/internal/retention"

	"gorm.io/gorm"
)

const FileName = "chat_ledger.db"

const idleChats = 64

type Store struct {
	*writer
	*reader
	summaries
	index.Relay
	retention.Deadletter
	retention.Reader
}

func Open(
	ctx context.Context,
	db *gorm.DB,
	clock func() time.Time,
) (
	s *Store,
	err error,
) {
	for _, ddl := range schema() {
		if err := db.Exec(ddl).Error; err != nil {
			return nil, fmt.Errorf("ledger: open: create schema: %w", err)
		}
	}
	reads := &reader{db: db}
	chats := &writer{db: db, clock: clock, reads: reads, chats: map[string]*chatWriter{}, idle: list.New()}
	s = &Store{
		writer:     chats,
		reader:     reads,
		summaries:  summaries{db: db, chats: chats},
		Relay:      index.NewRelay(db),
		Deadletter: retention.NewDeadletter(db, clock),
		Reader:     retention.NewReader(db),
	}
	if err := retention.Purge(ctx, db, clock); err != nil {
		slog.WarnContext(ctx, "ledger: open: purge dead letters (best-effort, the next open retries)", "err", err)
	}
	return s, nil
}

func schema() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS chat_ledger (
		chat_id TEXT NOT NULL, seq INTEGER NOT NULL, kind TEXT NOT NULL,
		turn_id TEXT NOT NULL DEFAULT '', scope TEXT NOT NULL DEFAULT '',
		at INTEGER NOT NULL,
		body BLOB NOT NULL,
		PRIMARY KEY (chat_id, seq)) WITHOUT ROWID`,
		`CREATE INDEX IF NOT EXISTS chat_ledger_by_turn ON chat_ledger (chat_id, turn_id, seq)`,
		`CREATE INDEX IF NOT EXISTS chat_ledger_call_inputs ON chat_ledger (` + callInput + `) WHERE ` + isCall,
		`CREATE INDEX IF NOT EXISTS chat_ledger_call_results ON chat_ledger (` + callResult + `) WHERE ` + isCall,
		`CREATE INDEX IF NOT EXISTS chat_ledger_torn_calls ON chat_ledger (chat_id) WHERE ` + isTornCall,
		`CREATE TABLE IF NOT EXISTS chat_ledger_heads (
		chat_id TEXT PRIMARY KEY, last_seq INTEGER NOT NULL, open INTEGER NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS chat_ledger_open_heads ON chat_ledger_heads (chat_id) WHERE open = 1`,
		`CREATE TABLE IF NOT EXISTS chat_ledger_sessions (
		provider TEXT NOT NULL, session_id TEXT NOT NULL, chat_id TEXT NOT NULL,
		PRIMARY KEY (provider, session_id)) WITHOUT ROWID`,
		`CREATE TABLE IF NOT EXISTS chat_ledger_relays (
		relay_id TEXT PRIMARY KEY, chat_id TEXT NOT NULL) WITHOUT ROWID`,
		`CREATE INDEX IF NOT EXISTS chat_ledger_relays_by_chat ON chat_ledger_relays (chat_id)`,
		`CREATE TABLE IF NOT EXISTS ledger_dead_letters (
		id INTEGER PRIMARY KEY AUTOINCREMENT, at INTEGER NOT NULL, chat_id TEXT NOT NULL DEFAULT '',
		runner_id TEXT NOT NULL, provider TEXT NOT NULL, event TEXT NOT NULL, reason TEXT NOT NULL,
		payload BLOB NOT NULL, truncated INTEGER NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS ledger_dead_letters_by_reason ON ledger_dead_letters (reason)`,
		`CREATE INDEX IF NOT EXISTS ledger_dead_letters_by_at ON ledger_dead_letters (at)`,
	}
}
