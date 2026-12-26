package read

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/table"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type source struct {
	h       home.Home
	dbs     map[string]*sql.DB
	tables  []table.Table
	sel     map[string]string
	byKey   map[string]bool
	runners map[string][]dialogue.Runner
	written time.Time
}

func OpenSource(
	ctx context.Context,
	h home.Home,
) (
	s *source,
	err error,
) {
	s = &source{
		h: h, dbs: map[string]*sql.DB{}, sel: map[string]string{}, byKey: map[string]bool{}, runners: map[string][]dialogue.Runner{},
	}
	if err := s.open(ctx); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

func (s *source) open(ctx context.Context) error {
	for _, name := range []string{chatdb.RunnerDB, chatdb.ActivityDB} {
		db, ok, err := storesqlite.OpenReadOnly(filepath.Join(s.h.Store(), name))
		if err != nil {
			return err
		}
		if ok {
			s.dbs[name] = db
		}
	}
	for _, t := range legacyTables() {
		if err := s.addTable(ctx, t); err != nil {
			return err
		}
	}
	runners, err := LiveRunners(ctx, s.h)
	if err != nil {
		return err
	}
	for _, run := range runners {
		s.runners[run.ChatID] = append(s.runners[run.ChatID], run)
	}
	s.written, err = modTime(filepath.Join(s.h.Store(), chatdb.RunnerDB))
	return err
}

func (s *source) addTable(
	ctx context.Context,
	t table.Table,
) error {
	db := s.dbs[t.Db]
	if db == nil {
		return nil
	}
	has, err := chatdb.TableColumns(ctx, db, t.Name)
	if err != nil || len(has) == 0 {
		return err
	}
	s.tables = append(s.tables, t)
	s.sel[t.Name] = t.SelectList(has)
	keyed, err := prefixKeyed(ctx, db, t.Name)
	s.byKey[t.Name] = keyed
	return err
}

func prefixKeyed(
	ctx context.Context,
	db *sql.DB,
	tableName string,
) (
	bool,
	error,
) {
	var hasKey int
	if err := db.QueryRowContext(ctx,
		"SELECT count(*) FROM pragma_table_info(?) WHERE name = 'key'", tableName).Scan(&hasKey); err != nil {
		return false, fmt.Errorf("chatledger: %s: %w", tableName, err)
	}
	if hasKey == 0 {
		return false, nil
	}
	var stray int
	err := db.QueryRowContext(ctx, `SELECT count(*) FROM `+tableName+` WHERE COALESCE(chat_id, '') != ''
		AND NOT (key IS NOT NULL
			AND substr(CAST(key AS BLOB), 1, length(CAST(chat_id AS BLOB))) = CAST(chat_id AS BLOB)
			AND substr(CAST(key AS BLOB), length(CAST(chat_id AS BLOB)) + 1, 1) = x'00')`).Scan(&stray)
	if err != nil {
		return false, fmt.Errorf("chatledger: %s: %w", tableName, err)
	}
	return stray == 0, nil
}

func (s *source) Close() error {
	var errs []error
	for _, db := range s.dbs {
		errs = append(errs, db.Close())
	}
	return errors.Join(errs...)
}

const chattedRows = "COALESCE(chat_id, '') != ''"

func (s *source) Ids(ctx context.Context) (
	[]string,
	error,
) {
	keys := map[string]*chatKey{}
	fold := func(r *chat.Reader) { foldKeys(keys, r) }
	for _, t := range s.tables {
		if err := s.query(ctx, t, chattedRows, nil, scanFold(t, fold)); err != nil {
			return nil, err
		}
	}
	if err := s.journals(fold); err != nil {
		return nil, err
	}
	for id := range s.runners {
		fold(&chat.Reader{Chats: map[string]*chat.Chat{id: {ChatID: id}}})
	}
	return s.sortedIDs(keys), nil
}

func scanFold(
	t table.Table,
	fold func(*chat.Reader),
) func(*sql.Rows) error {
	return func(rows *sql.Rows) error {
		r := newReader()
		if err := t.Scan(r, rows); err != nil {
			return err
		}
		fold(r)
		return nil
	}
}

func foldKeys(
	keys map[string]*chatKey,
	r *chat.Reader,
) {
	for id, found := range r.Chats {
		k := keys[id]
		if k == nil {
			k = &chatKey{}
			keys[id] = k
		}
		k.oldest = chat.Earliest(k.oldest, chat.Oldest(*found))
		k.undated = k.undated || slices.ContainsFunc(found.Conversations, chat.UndatedConversation)
	}
}

func (s *source) sortedIDs(keys map[string]*chatKey) (ids []string) {
	at := func(id string) time.Time {
		if k := keys[id]; !k.oldest.IsZero() || !k.undated {
			return k.oldest
		}
		return s.written
	}
	ids = make([]string, 0, len(keys))
	for id := range keys {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(
		a string,
		b string,
	) int {
		return cmp.Or(at(a).Compare(at(b)), cmp.Compare(a, b))
	})
	return ids
}

func (s *source) journals(fold func(*chat.Reader)) error {
	chatsDir := filepath.Join(s.h.Root(), "chats")
	dirs, err := chatdb.ReadDir(chatsDir)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		r := newReader()
		if err := r.Journal(chatsDir, d.Name()); err != nil {
			return err
		}
		fold(r)
	}
	return nil
}

func (s *source) Load(
	ctx context.Context,
	id string,
) (
	chat.Chat,
	error,
) {
	r := newReader()
	r.Chat(id)
	for _, t := range s.tables {
		where, args := "chat_id = ?", []any{id}
		if s.byKey[t.Name] {
			where, args = where+" AND key >= ? AND key < ?", append(args, id+"\x00", id+"\x01")
		}
		err := s.query(ctx, t, where+" ORDER BY "+t.Order, args, func(rows *sql.Rows) error { return t.Scan(r, rows) })
		if err != nil {
			return chat.Chat{}, err
		}
	}
	r.Chats[id].Runners = append(r.Chats[id].Runners, s.runners[id]...)
	chatsDir := filepath.Join(s.h.Root(), "chats")
	if isDir(filepath.Join(chatsDir, id)) {
		if err := r.Journal(chatsDir, id); err != nil {
			return chat.Chat{}, err
		}
	}
	return dated(*r.Chats[id], s.written), nil
}

func (s *source) query(
	ctx context.Context,
	t table.Table,
	where string,
	args []any,
	scan func(*sql.Rows) error,
) (err error) {
	rows, err := s.dbs[t.Db].QueryContext(ctx, "SELECT "+s.sel[t.Name]+" FROM "+t.Name+" WHERE "+where, args...)
	if err != nil {
		return fmt.Errorf("chatledger: %s: %w", t.Name, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("chatledger: %s: %w", t.Name, err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("chatledger: %s: %w", t.Name, err)
	}
	return nil
}

func isDir(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}
