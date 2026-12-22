package terminal_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	internalterminal "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/terminal"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var (
	errTerminalRefused = errors.New("terminal store refused the session")
	errTerminalOpen    = errors.New("terminal store unavailable")
)

type recordedTerminals struct {
	sessions map[string]terminal.Record
	puts     int
	failPut  bool
	openErr  error
	closed   int
}

func newRecordedTerminals() *recordedTerminals {
	return &recordedTerminals{sessions: map[string]terminal.Record{}}
}

func (r *recordedTerminals) Open(
	context.Context,
	home.Home,
) (
	internalterminal.Writer,
	error,
) {
	return r, r.openErr
}

func (r *recordedTerminals) PutSession(
	_ context.Context,
	record terminal.Record,
) error {
	if r.failPut {
		r.failPut = false
		return errTerminalRefused
	}
	r.puts++
	r.sessions[record.ID] = record
	return nil
}

func (r *recordedTerminals) Close() error {
	r.closed++
	return nil
}

func runTerminals(
	t *testing.T,
	h home.Home,
	destination internalterminal.Destination,
) error {
	t.Helper()
	sess, err := migration.Begin(context.Background(), h, migrateapply.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = migrateapply.Routine{Apply: spacefix.SkipStep}
	}
	impls[catalog.SplitViewDB] = internalterminal.Impl(destination)
	return fixture.RunAll(context.Background(), sess, impls)
}

func seedTerminalSessions(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	seen := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	WithDB(t, location.ViewPath(h), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(&legacy.Project{}, &internalterminal.Session{}))
		require.NoError(t, db.Create([]internalterminal.Session{
			{SessionID: "s2", ChatID: "c2", ProjectID: "p1", RepositoryID: "r1", CWD: "/w2", Shell: "/bin/zsh", ProfileID: "pr", State: "running", CreatedAt: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC), LastActiveAt: seen},
			{SessionID: "s1", ChatID: "c1", ProjectID: "p1", RepositoryID: "r1", CWD: "/w1", Shell: "/bin/bash", State: "running"},
		}).Error)
	})
}

func TestTerminalImpl_CarriesEverySessionToItsThread(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedTerminalSessions(t, h)
	written := newRecordedTerminals()

	require.NoError(t, runTerminals(t, h, written))

	assert.Equal(t, terminal.Record{
		ID: "s2", ThreadID: "c2", SpaceID: "p1", CWD: "/w2", Shell: "/bin/zsh", ProfileID: "pr",
		CreatedAt: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC), LastActiveAt: time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC),
	}, written.sessions["s2"])
	assert.Equal(t, "c1", written.sessions["s1"].ThreadID)
	assert.Len(t, written.sessions, 2)
	assert.Equal(t, 1, written.closed)
}

func TestTerminalImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedTerminalSessions(t, h)
	written := newRecordedTerminals()
	written.failPut = true

	var halt *migratehalt.Halt
	err := runTerminals(t, h, written)
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errTerminalRefused.Error())

	require.NoError(t, runTerminals(t, h, written))
	require.NoError(t, runTerminals(t, h, written))

	assert.Equal(t, 2, written.puts)
	assert.Len(t, written.sessions, 2)
}

func TestTerminalImpl_HaltsWhenTheDestinationIsUnavailable(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedTerminalSessions(t, h)
	written := &recordedTerminals{openErr: errTerminalOpen}

	var halt *migratehalt.Halt
	err := runTerminals(t, h, written)

	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errTerminalOpen.Error())
}

func TestTerminalImpl_AHomeWithoutSessionsOpensNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	WithDB(t, location.ViewPath(h), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(&legacy.Project{}))
	})
	written := &recordedTerminals{openErr: errTerminalOpen}

	require.NoError(t, runTerminals(t, h, written))

	assert.Zero(t, written.puts)
}

func WithDB(
	t *testing.T,
	path string,
	fn func(db *gormdb.DB),
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	fn(db)
	require.NoError(t, location.CloseGorm(db, path))
}

func RunSplit(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	cat, err := migrate.NewCatalog(
		migratestep.Step{Number: catalog.LedgerLayout, Name: "ledger-layout", Phase: migratestep.PreOpen, From: 0, To: catalog.LegacyLayout, Plan: catalog.PlanLedgerLayout},
		migratestep.Step{Number: catalog.SplitViewDB, Name: "split-view-db", Phase: migratestep.PreOpen, From: catalog.LegacyLayout, To: catalog.LegacyLayout, Plan: splitviewdb.Plan},
	)
	require.NoError(t, err)
	sess, err := migrate.Begin(context.Background(), h, cat, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	require.NoError(t, sess.RunPreOpen(context.Background(), apply.Routines{catalog.LedgerLayout: {Apply: catalog.RecordLayout}, catalog.SplitViewDB: splitviewdb.Impl()}))
	require.NoError(t, sess.Close())
}
