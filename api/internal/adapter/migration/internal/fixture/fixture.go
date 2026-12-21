package fixture

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/session"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
)

func BootLegacy(
	t *testing.T,
	h home.Home,
) *session.Session {
	t.Helper()
	sess, err := migration.Begin(context.Background(), h, setting.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })
	require.NoError(t, sess.RunPreOpen(context.Background(), migration.PreOpenImpls()))
	return sess
}

func FinishLegacy(
	t *testing.T,
	sess *session.Session,
) {
	t.Helper()
	noop := apply.Impl{Apply: catalog.RecordLayout}
	impls := apply.Impls{}
	for _, number := range catalog.ImportSteps() {
		impls[number] = noop
	}
	require.NoError(t, sess.RunPostOpen(context.Background(), impls))
	require.NoError(t, sess.Close())
}

func ExecViewDB(
	t *testing.T,
	h home.Home,
	sql string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(h.State(), 0o700))
	db, err := storesqlite.OpenDB(viewdb.Path(h))
	require.NoError(t, err)
	require.NoError(t, db.Exec(sql).Error)
	require.NoError(t, viewdb.Close(db))
}

func viewDBHasTable(
	t *testing.T,
	h home.Home,
	table string,
) bool {
	t.Helper()
	db, err := storesqlite.OpenDB(viewdb.Path(h))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, viewdb.Close(db)) })
	return db.Migrator().HasTable(table)
}

func RunAll(
	ctx context.Context,
	sess *session.Session,
	impls apply.Impls,
) error {
	if err := sess.RunPreOpen(ctx, impls); err != nil {
		return err
	}
	return sess.RunPostOpen(ctx, impls)
}

func StoreDir(
	t *testing.T,
	h home.Home,
) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(h.Store(), 0o700))
	return h.Store()
}
