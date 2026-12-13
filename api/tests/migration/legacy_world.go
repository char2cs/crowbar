package migration

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type legacyWorld struct {
	snapshot legacy.LegacySnapshot
	records  legacy.LegacyRecords
	chats    []domain.Chat
	ledgers  map[string][]ledger.Row
	ops      []domain.Operation
}

func (w legacyWorld) Snapshot(
	context.Context,
	home.Home,
) (
	legacy.LegacySnapshot,
	error,
) {
	return w.snapshot, nil
}

func (w legacyWorld) Chats(
	context.Context,
	home.Home,
) (
	[]domain.Chat,
	error,
) {
	return w.chats, nil
}

func (w legacyWorld) Rows(
	_ context.Context,
	chatID string,
) (
	[]ledger.Row,
	error,
) {
	return w.ledgers[chatID], nil
}

func (w legacyWorld) Operations(
	context.Context,
	home.Home,
) (
	[]domain.Operation,
	error,
) {
	return w.ops, nil
}

func openGorm(
	t *testing.T,
	file string,
) *gorm.DB {
	t.Helper()
	db, err := storesqlite.OpenDB(file)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, dbErr := db.DB()
		require.NoError(t, dbErr)
		require.NoError(t, sqlDB.Close())
	})
	return db
}

func readChats(
	t *testing.T,
	file string,
) (
	chats []domain.Chat,
) {
	t.Helper()
	for _, data := range queryTexts(t, file, "SELECT data FROM agent_chats_read ORDER BY id") {
		var chat domain.Chat
		require.NoError(t, json.Unmarshal([]byte(data), &chat))
		chats = append(chats, chat)
	}
	return chats
}

func readLedgers(
	t *testing.T,
	file string,
) (
	rows map[string][]ledger.Row,
) {
	t.Helper()
	rows = map[string][]ledger.Row{}
	found, err := openSQL(t, file).QueryContext(t.Context(),
		"SELECT chat_id, seq, kind, turn_id, scope, at, body FROM chat_ledger ORDER BY chat_id, seq")
	require.NoError(t, err)
	defer func() { require.NoError(t, found.Close()) }()
	for found.Next() {
		var row ledger.Row
		var kind string
		var at int64
		var body []byte
		require.NoError(t, found.Scan(&row.ChatID, &row.Seq, &kind, &row.TurnID, &row.Scope, &at, &body))
		row.Kind, row.At, row.Body = ledger.Kind(kind), time.UnixMicro(at).UTC(), body
		rows[row.ChatID] = append(rows[row.ChatID], row)
	}
	require.NoError(t, found.Err())
	return rows
}

func (w legacyWorld) impls(
	r *Recorder,
) (
	impls migrate.Impls,
) {
	impls = legacy.Impls(legacy.ImplArgs{})
	impls[legacy.StepSpaces] = legacy.SpacesImpl(w, opener[legacy.SpaceSession]{spaceSession{r}})
	impls[legacy.StepFolders] = chain(
		legacy.FoldersImpl(w, w, opener[legacy.FolderSession]{r}),
		legacy.PendingImpl(w, w, opener[legacy.PendingSession]{r}, fixedClock{at: time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)}),
	)
	impls[legacy.StepThreads] = legacy.ThreadsImpl(w, w, opener[legacy.ThreadSession]{r})
	impls[legacy.StepSplitViewDB] = legacy.SplitImpl()
	impls[legacy.StepThreadData] = legacy.ThreadDataImpl()
	impls[legacy.StepHandOff] = chain(
		legacy.HandoffImpl(legacy.HandoffSources{Records: w.records, Placements: cachedPlacements{w.snapshot.Home}, Ledger: w, Store: r}),
		legacy.MoveImpl(w, w, w, r),
	)
	impls[legacy.StepDrop] = legacy.DropImpl(w, opener[legacy.DropSession]{r})
	return impls
}

func chain(
	impls ...migrate.Impl,
) migrate.Impl {
	return migrate.Impl{Apply: func(
		ctx context.Context,
		env migrate.Env,
		cp *migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		return applyAll(ctx, env, cp, impls)
	}}
}

func applyAll(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
	impls []migrate.Impl,
) (
	total migrate.Counts,
	err error,
) {
	total = migrate.Counts{}
	for _, impl := range impls {
		counts, applyErr := impl.Apply(ctx, env, cp)
		if applyErr != nil {
			return nil, applyErr
		}
		total.Add(counts)
	}
	return total, nil
}

func readWorld(
	t *testing.T,
	h home.Home,
) (
	w legacyWorld,
) {
	t.Helper()
	state := filepath.Join(h.Root(), "state")
	view := openGorm(t, filepath.Join(state, "view.db"))
	trees := legacy.NewLegacyEventPlacements(
		filepath.Join(state, "events", "agent_chat.db"),
		filepath.Join(state, "events", "tree.db"),
	)
	w.records = legacy.NewLegacyStoreRecords(view, openGorm(t, filepath.Join(state, "store", "workspace.db")))
	snapshot, err := legacy.ReadLegacy(t.Context(), legacy.LegacySources{
		Records: w.records, Placements: trees, Folders: trees,
	})
	require.NoError(t, err)
	w.snapshot = snapshot
	require.NoError(t, view.WithContext(t.Context()).Find(&w.ops).Error)
	w.chats = readChats(t, filepath.Join(state, "store", "agent_chat.db"))
	w.ledgers = readLedgers(t, filepath.Join(state, "store", "chat_ledger.db"))
	return w
}

func openSQL(
	t *testing.T,
	file string,
) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", file)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

func queryTexts(
	t *testing.T,
	file string,
	query string,
) (
	values []string,
) {
	t.Helper()
	rows, err := openSQL(t, file).QueryContext(t.Context(), query)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	for rows.Next() {
		var value string
		require.NoError(t, rows.Scan(&value))
		values = append(values, value)
	}
	require.NoError(t, rows.Err())
	return values
}
