package splitfix

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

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
		migratestep.Step{Number: step.LedgerLayout, Name: "ledger-layout", Phase: migratestep.PreOpen, From: 0, To: step.LegacyLayout, Plan: catalog.PlanLedgerLayout},
		migratestep.Step{Number: step.SplitViewDB, Name: "split-view-db", Phase: migratestep.PreOpen, From: step.LegacyLayout, To: step.LegacyLayout, Plan: split.Plan},
	)
	require.NoError(t, err)
	sess, err := migrate.Begin(context.Background(), h, cat, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	require.NoError(t, sess.RunPreOpen(context.Background(), apply.Routines{step.LedgerLayout: {Apply: catalog.RecordLayout}, step.SplitViewDB: split.Impl()}))
	require.NoError(t, sess.Close())
}
