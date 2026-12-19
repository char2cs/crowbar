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

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	tablepkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/table"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type chatledgerSource struct {
	h       home.Home
	dbs     map[string]*sql.DB
	tables  []tablepkg.Table
	sel     map[string]string
	byKey   map[string]bool
	runners map[string][]dialogue.Runner
	written time.Time
}

func OpenSource(
	ctx context.Context,
	h home.Home,
) (
	s *chatledgerSource,
	err error,
) {
	s = &chatledgerSource{
		h: h, dbs: map[string]*sql.DB{}, sel: map[string]string{}, byKey: map[string]bool{}, runners: map[string][]dialogue.Runner{},
	}
	if err := s.open(ctx); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

func (s *chatledgerSource) open(ctx context.Context) error {
	for _, name := range []string{legacydb.RunnerDB, legacydb.ActivityDB} {
		db, ok, err := legacydb.OpenLegacy(filepath.Join(s.h.Store(), name))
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
	s.written, err = modTime(filepath.Join(s.h.Store(), legacydb.RunnerDB))
	return err
}

func (s *chatledgerSource) addTable(
	ctx context.Context,
	t tablepkg.Table,
) error {
	db := s.dbs[t.Db]
	if db == nil {
		return nil
	}
	has, err := legacydb.TableColumns(ctx, db, t.Name)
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
	table string,
) (
	bool,
	error,
) {
	var hasKey int
	if err := db.QueryRowContext(ctx,
		"SELECT count(*) FROM pragma_table_info(?) WHERE name = 'key'", table).Scan(&hasKey); err != nil {
		return false, fmt.Errorf("chatledger: %s: %w", table, err)
	}
	if hasKey == 0 {
		return false, nil
	}
	var stray int
	err := db.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE COALESCE(chat_id, '') != ''
		AND NOT (key IS NOT NULL
			AND substr(CAST(key AS BLOB), 1, length(CAST(chat_id AS BLOB))) = CAST(chat_id AS BLOB)
			AND substr(CAST(key AS BLOB), length(CAST(chat_id AS BLOB)) + 1, 1) = x'00')`).Scan(&stray)
	if err != nil {
		return false, fmt.Errorf("chatledger: %s: %w", table, err)
	}
	return stray == 0, nil
}

func (s *chatledgerSource) Close() error {
	var errs []error
	for _, db := range s.dbs {
		errs = append(errs, db.Close())
	}
	return errors.Join(errs...)
}

const chattedRows = "COALESCE(chat_id, '') != ''"

func (s *chatledgerSource) Ids(ctx context.Context) (
	[]string,
	error,
) {
	keys := map[string]*chatledgerChatKey{}
	fold := func(r *legacychat.Reader) { foldKeys(keys, r) }
	for _, t := range s.tables {
		if err := s.query(ctx, t, chattedRows, nil, scanFold(t, fold)); err != nil {
			return nil, err
		}
	}
	if err := s.journals(fold); err != nil {
		return nil, err
	}
	for id := range s.runners {
		fold(&legacychat.Reader{Chats: map[string]*legacychat.Chat{id: {ChatID: id}}})
	}
	return s.sortedIDs(keys), nil
}

func scanFold(
	t tablepkg.Table,
	fold func(*legacychat.Reader),
) func(*sql.Rows) error {
	return func(rows *sql.Rows) error {
		r := &legacychat.Reader{Chats: map[string]*legacychat.Chat{}}
		if err := t.Scan(r, rows); err != nil {
			return err
		}
		fold(r)
		return nil
	}
}

func foldKeys(
	keys map[string]*chatledgerChatKey,
	r *legacychat.Reader,
) {
	for id, chat := range r.Chats {
		k := keys[id]
		if k == nil {
			k = &chatledgerChatKey{}
			keys[id] = k
		}
		k.oldest = legacychat.Earliest(k.oldest, legacychat.Oldest(*chat))
		k.undated = k.undated || slices.ContainsFunc(chat.Conversations, legacychat.UndatedConversation)
	}
}

func (s *chatledgerSource) sortedIDs(keys map[string]*chatledgerChatKey) (ids []string) {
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

func (s *chatledgerSource) journals(fold func(*legacychat.Reader)) error {
	chatsDir := filepath.Join(s.h.Root(), "chats")
	dirs, err := legacydb.ReadDir(chatsDir)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		r := &legacychat.Reader{Chats: map[string]*legacychat.Chat{}}
		if err := r.Journal(chatsDir, d.Name()); err != nil {
			return err
		}
		fold(r)
	}
	return nil
}

func (s *chatledgerSource) Load(
	ctx context.Context,
	id string,
) (
	legacychat.Chat,
	error,
) {
	r := &legacychat.Reader{Chats: map[string]*legacychat.Chat{}}
	r.Chat(id)
	for _, t := range s.tables {
		where, args := "chat_id = ?", []any{id}
		if s.byKey[t.Name] {
			where, args = where+" AND key >= ? AND key < ?", append(args, id+"\x00", id+"\x01")
		}
		err := s.query(ctx, t, where+" ORDER BY "+t.Order, args, func(rows *sql.Rows) error { return t.Scan(r, rows) })
		if err != nil {
			return legacychat.Chat{}, err
		}
	}
	r.Chats[id].Runners = append(r.Chats[id].Runners, s.runners[id]...)
	chatsDir := filepath.Join(s.h.Root(), "chats")
	if isDir(filepath.Join(chatsDir, id)) {
		if err := r.Journal(chatsDir, id); err != nil {
			return legacychat.Chat{}, err
		}
	}
	return dated(*r.Chats[id], s.written), nil
}

func (s *chatledgerSource) query(
	ctx context.Context,
	t tablepkg.Table,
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
