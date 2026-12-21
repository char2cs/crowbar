package ledger

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

const FileName = "chat_ledger.db"

type Store struct {
	db    *gorm.DB
	clock func() time.Time

	mu      sync.Mutex
	writers map[string]*chatWriter
	subs    []Subscriber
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
	s = &Store{db: db, clock: clock, writers: map[string]*chatWriter{}}
	if err := s.purgeDeadLetters(ctx); err != nil {
		slog.WarnContext(ctx, "ledger: open: purge dead letters (best-effort, the next open retries)", "err", err)
	}
	return s, nil
}

func (s *Store) Subscribe(fn Subscriber) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subs = append(s.subs, fn)
}

func (s *Store) Do(
	ctx context.Context,
	chatID string,
	decide func(ledger.State) ([]ledgerrow.Row, error),
) (
	[]ledgerrow.Row,
	ledger.State,
	error,
) {
	w := s.writer(chatID)
	w.mu.Lock()
	defer w.mu.Unlock()
	cur, err := s.load(ctx, chatID, w)
	if err != nil {
		return nil, ledger.State{}, err
	}
	rows, err := decide(cur.Clone())
	if err != nil || len(rows) == 0 {
		return nil, cur.Clone(), err
	}
	stamped, next, err := s.stamp(chatID, cur, rows)
	if err != nil {
		return nil, cur.Clone(), err
	}
	if err := s.commit(ctx, chatID, stamped, next); err != nil {
		return nil, cur.Clone(), err
	}
	w.state = &next
	w.wake()
	for _, fn := range s.subscribers() {
		fn(chatID, stamped, next)
	}
	return stamped, next.Clone(), nil
}

func (s *Store) Append(
	ctx context.Context,
	chatID string,
	rows ...ledgerrow.Row,
) (
	[]ledgerrow.Row,
	ledger.State,
	error,
) {
	return s.Do(ctx, chatID, func(ledger.State) (
		[]ledgerrow.Row,
		error,
	) {
		return rows, nil
	})
}

func (s *Store) State(
	ctx context.Context,
	chatID string,
) (
	ledger.State,
	error,
) {
	w := s.writer(chatID)
	w.mu.Lock()
	defer w.mu.Unlock()
	cur, err := s.load(ctx, chatID, w)
	if err != nil {
		return ledger.State{}, err
	}
	return cur.Clone(), nil
}

func (s *Store) View(
	ctx context.Context,
	chatID string,
	fn func(ledger.State) error,
) error {
	w := s.writer(chatID)
	w.mu.Lock()
	defer w.mu.Unlock()
	cur, err := s.load(ctx, chatID, w)
	if err != nil {
		return err
	}
	return fn(cur.Clone())
}

func (s *Store) Watch(
	ctx context.Context,
	chatID string,
) (
	ledger.State,
	<-chan struct{},
	error,
) {
	w := s.writer(chatID)
	w.mu.Lock()
	defer w.mu.Unlock()
	cur, err := s.load(ctx, chatID, w)
	if err != nil {
		return ledger.State{}, nil, err
	}
	if w.changed == nil {
		w.changed = make(chan struct{})
	}
	return cur.Clone(), w.changed, nil
}

func (s *Store) Forget(
	ctx context.Context,
	chatID string,
) error {
	w := s.writer(chatID)
	w.mu.Lock()
	defer w.mu.Unlock()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return deleteChat(tx, chatID)
	})
	if err != nil {
		return fmt.Errorf("ledger: forget %s: %w", chatID, err)
	}
	w.state = nil
	w.wake()
	return nil
}

func deleteChat(
	tx *gorm.DB,
	chatID string,
) error {
	for _, statement := range forgetStatements() {
		if err := tx.Exec(statement, chatID).Error; err != nil {
			return fmt.Errorf("%s: %w", statement, err)
		}
	}
	return nil
}

func (s *Store) writer(chatID string) *chatWriter {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.writers[chatID]
	if !ok {
		w = &chatWriter{}
		s.writers[chatID] = w
	}
	return w
}

func (s *Store) subscribers() []Subscriber {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.subs)
}

func (s *Store) load(
	ctx context.Context,
	chatID string,
	w *chatWriter,
) (
	ledger.State,
	error,
) {
	if w.state != nil {
		return *w.state, nil
	}
	rows, err := s.Read(ctx, chatID, 0, 0)
	if err != nil {
		return ledger.State{}, err
	}
	st := ledger.Fold(chatID, rows)
	w.state = &st
	return st, nil
}

func (s *Store) stamp(
	chatID string,
	cur ledger.State,
	rows []ledgerrow.Row,
) (
	stamped []ledgerrow.Row,
	next ledger.State,
	err error,
) {
	next = cur.Clone()
	stamped = make([]ledgerrow.Row, 0, len(rows))
	for _, r := range rows {
		ended, err := next.CompactionEndedBefore(r)
		if err != nil {
			return nil, cur, fmt.Errorf("ledger: append to %s: end the compaction: %w", chatID, err)
		}
		placed, err := s.place(chatID, &next, append(ended, r))
		if err != nil {
			return nil, cur, err
		}
		stamped = append(stamped, placed...)
	}
	return stamped, next, nil
}

func (s *Store) place(
	chatID string,
	next *ledger.State,
	rows []ledgerrow.Row,
) (
	[]ledgerrow.Row,
	error,
) {
	for i := range rows {
		rows[i].ChatID, rows[i].Seq, rows[i].At = chatID, next.Head()+1, fromMicros(s.clock().UnixMicro())
		if err := ledger.Check(rows[i]); err != nil {
			return nil, fmt.Errorf("ledger: append to %s: %w", chatID, err)
		}
		next.Apply(rows[i])
	}
	return rows, nil
}

func (s *Store) commit(
	ctx context.Context,
	chatID string,
	rows []ledgerrow.Row,
	next ledger.State,
) error {
	moved := movedAway(rows)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := insertRows(tx, chatID, rows, moved); err != nil {
			return err
		}
		return saveHead(tx, chatID, next)
	})
	if err != nil {
		return fmt.Errorf("ledger: append to %s: %w", chatID, err)
	}
	return nil
}

func insertRows(
	tx *gorm.DB,
	chatID string,
	rows []ledgerrow.Row,
	moved map[sessionKey]struct{},
) error {
	for _, r := range rows {
		if err := tx.Exec(
			`INSERT INTO chat_ledger (chat_id, seq, kind, turn_id, scope, at, body) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.ChatID, r.Seq, string(r.Kind), r.TurnID, r.Scope, r.At.UnixMicro(), []byte(r.Body),
		).Error; err != nil {
			return fmt.Errorf("row %d: %w", r.Seq, err)
		}
		if err := indexSession(tx, chatID, r, moved); err != nil {
			return fmt.Errorf("row %d: %w", r.Seq, err)
		}
	}
	return nil
}

func saveHead(
	tx *gorm.DB,
	chatID string,
	next ledger.State,
) error {
	open := 0
	if next.HasOpenWork() {
		open = 1
	}
	err := tx.Exec(
		`INSERT INTO chat_ledger_heads (chat_id, last_seq, open) VALUES (?, ?, ?)
		 ON CONFLICT(chat_id) DO UPDATE SET last_seq = excluded.last_seq, open = excluded.open`,
		chatID, next.Head(), open,
	).Error
	if err != nil {
		return fmt.Errorf("head: %w", err)
	}
	return nil
}

func forgetStatements() []string {
	return []string{
		`DELETE FROM chat_ledger WHERE chat_id = ?`,
		`DELETE FROM chat_ledger_heads WHERE chat_id = ?`,
		`DELETE FROM chat_ledger_sessions WHERE chat_id = ?`,
		`DELETE FROM chat_ledger_relays WHERE chat_id = ?`,
		`DELETE FROM ledger_dead_letters WHERE chat_id = ?`,
	}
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
		`CREATE TABLE IF NOT EXISTS chat_ledger_heads (
		chat_id TEXT PRIMARY KEY, last_seq INTEGER NOT NULL, open INTEGER NOT NULL)`,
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
