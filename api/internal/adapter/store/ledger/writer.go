package ledger

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/ledger/internal/index"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

var ErrChatNotEmpty = errors.New("ledger: import into a chat that has rows")

var ErrHeadMoved = errors.New("ledger: import after a head the chat has moved from")

type writer struct {
	db    *gorm.DB
	clock func() time.Time
	reads *reader

	mu    sync.Mutex
	chats map[string]*chatWriter
	idle  *list.List
	subs  []Subscriber
}

func (s *writer) Import(
	ctx context.Context,
	chatID string,
	rows []ledgerrow.Row,
) error {
	return s.importAt(ctx, chatID, 0, rows, ErrChatNotEmpty)
}

func (s *writer) ImportAfter(
	ctx context.Context,
	chatID string,
	head int64,
	rows []ledgerrow.Row,
) error {
	return s.importAt(ctx, chatID, head, rows, ErrHeadMoved)
}

func (s *writer) importAt(
	ctx context.Context,
	chatID string,
	head int64,
	rows []ledgerrow.Row,
	moved error,
) error {
	w, done := s.lock(chatID)
	defer done()
	cur, err := s.load(ctx, chatID, w)
	if err != nil {
		return err
	}
	if cur.Head() != head {
		return fmt.Errorf("ledger: import %s: %w", chatID, moved)
	}
	if len(rows) == 0 {
		return nil
	}
	kept, next, err := checkImport(chatID, head, cur, rows)
	if err != nil {
		return err
	}
	if err := s.commit(ctx, chatID, kept, next); err != nil {
		return err
	}
	w.state = nil
	w.wake()
	return nil
}

func checkImport(
	chatID string,
	head int64,
	cur ledger.State,
	rows []ledgerrow.Row,
) (
	kept []ledgerrow.Row,
	next ledger.State,
	err error,
) {
	next = cur.Clone()
	kept = make([]ledgerrow.Row, 0, len(rows))
	for i, r := range rows {
		if r.ChatID != chatID || r.Seq != head+int64(i+1) {
			return nil, cur, fmt.Errorf("ledger: import %s: %w: row %d is %s seq %d", chatID, ledgerrow.ErrMalformed, i+1, r.ChatID, r.Seq)
		}
		r.At = fromMicros(r.At.UnixMicro())
		if err := ledger.Check(r); err != nil {
			return nil, cur, fmt.Errorf("ledger: import %s: %w", chatID, err)
		}
		next.Apply(r)
		kept = append(kept, r)
	}
	return kept, next, nil
}

func (s *writer) Subscribe(fn Subscriber) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subs = append(s.subs, fn)
}

func (s *writer) Do(
	ctx context.Context,
	chatID string,
	decide func(ledger.State) ([]ledgerrow.Row, error),
) (
	[]ledgerrow.Row,
	ledger.State,
	error,
) {
	w, done := s.lock(chatID)
	defer done()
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

func (s *writer) Append(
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

func (s *writer) State(
	ctx context.Context,
	chatID string,
) (
	ledger.State,
	error,
) {
	w, done := s.lock(chatID)
	defer done()
	cur, err := s.load(ctx, chatID, w)
	if err != nil {
		return ledger.State{}, err
	}
	return cur.Clone(), nil
}

func (s *writer) Summary(
	ctx context.Context,
	chatID string,
) (
	ledger.Summary,
	error,
) {
	w, done := s.lock(chatID)
	defer done()
	idle, err := s.reads.idle(ctx, chatID)
	if err != nil {
		return ledger.Summary{}, err
	}
	if w.state == nil && idle {
		return s.reads.lastExchange(ctx, chatID)
	}
	cur, err := s.load(ctx, chatID, w)
	return cur.Summary(), err
}

func (s *writer) Summaries(
	ctx context.Context,
	chatIDs []string,
) (
	found map[string]ledger.Summary,
	err error,
) {
	busy, err := s.reads.busy(ctx, chatIDs)
	if err != nil {
		return nil, err
	}
	found, err = s.reads.lastExchanges(ctx, chatIDs, busy)
	if err != nil {
		return nil, err
	}
	for id := range busy {
		if found[id], err = s.Summary(ctx, id); err != nil {
			return nil, err
		}
	}
	return found, nil
}

func (s *writer) View(
	ctx context.Context,
	chatID string,
	fn func(ledger.State) error,
) error {
	w, done := s.lock(chatID)
	defer done()
	cur, err := s.load(ctx, chatID, w)
	if err != nil {
		return err
	}
	return fn(cur.Clone())
}

func (s *writer) Watch(
	ctx context.Context,
	chatID string,
) (
	ledger.State,
	<-chan struct{},
	error,
) {
	w, done := s.lock(chatID)
	defer done()
	cur, err := s.load(ctx, chatID, w)
	if err != nil {
		return ledger.State{}, nil, err
	}
	if w.changed == nil {
		w.changed = make(chan struct{})
	}
	return cur.Clone(), w.changed, nil
}

func (s *writer) Forget(
	ctx context.Context,
	chatID string,
) error {
	w, done := s.lock(chatID)
	defer done()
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

func (s *writer) Release(chatID string) {
	w, done := s.lock(chatID)
	defer done()
	w.state = nil
	w.wake()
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

func (s *writer) lock(chatID string) (
	w *chatWriter,
	done func(),
) {
	w = s.acquire(chatID)
	w.mu.Lock()
	return w, func() {
		w.mu.Unlock()
		s.release(w)
	}
}

func (s *writer) acquire(chatID string) *chatWriter {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.chats[chatID]
	if !ok {
		w = &chatWriter{id: chatID}
		s.chats[chatID] = w
	}
	if w.idle != nil {
		s.idle.Remove(w.idle)
		w.idle = nil
	}
	w.users++
	return w
}

func (s *writer) release(w *chatWriter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.users--
	if w.users > 0 || w.changed != nil {
		return
	}
	if w.state == nil {
		delete(s.chats, w.id)
		return
	}
	w.idle = s.idle.PushFront(w)
	s.evict()
}

func (s *writer) evict() {
	for s.idle.Len() > idleChats {
		oldest, ok := s.idle.Remove(s.idle.Back()).(*chatWriter)
		if ok {
			delete(s.chats, oldest.id)
		}
	}
}

func (s *writer) subscribers() []Subscriber {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.subs)
}

func (s *writer) load(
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
	rows, err := s.reads.Read(ctx, chatID, 0, 0)
	if err != nil {
		return ledger.State{}, err
	}
	st := ledger.Fold(chatID, rows)
	w.state = &st
	return st, nil
}

func (s *writer) stamp(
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

func (s *writer) place(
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

func (s *writer) commit(
	ctx context.Context,
	chatID string,
	rows []ledgerrow.Row,
	next ledger.State,
) error {
	moved := index.Moved(rows)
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
	moved map[index.Key]struct{},
) error {
	for _, r := range rows {
		if err := tx.Exec(
			`INSERT INTO chat_ledger (chat_id, seq, kind, turn_id, scope, at, body) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.ChatID, r.Seq, string(r.Kind), r.TurnID, r.Scope, r.At.UnixMicro(), []byte(r.Body),
		).Error; err != nil {
			return fmt.Errorf("row %d: %w", r.Seq, err)
		}
		if err := index.Session(tx, chatID, r, moved); err != nil {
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
