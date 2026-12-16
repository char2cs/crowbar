package migration

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func bootLegacy(
	t *testing.T,
	h home.Home,
) *migrate.Session {
	t.Helper()
	sess, err := Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })
	require.NoError(t, sess.RunPreOpen(context.Background(), PreOpenImpls()))
	return sess
}

func finishLegacy(
	t *testing.T,
	sess *migrate.Session,
) {
	t.Helper()
	noop := migrate.Impl{Apply: recordLayout}
	impls := migrate.Impls{}
	for _, number := range importSteps() {
		impls[number] = noop
	}
	require.NoError(t, sess.RunPostOpen(context.Background(), impls))
	require.NoError(t, sess.Close())
}

func execViewDB(
	t *testing.T,
	h home.Home,
	sql string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(h.State(), 0o700))
	db, err := storesqlite.OpenDB(viewDBPath(h))
	require.NoError(t, err)
	require.NoError(t, db.Exec(sql).Error)
	require.NoError(t, closeDB(db))
}

func viewDBHasTable(
	t *testing.T,
	h home.Home,
	table string,
) bool {
	t.Helper()
	db, err := storesqlite.OpenDB(viewDBPath(h))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, closeDB(db)) })
	return db.Migrator().HasTable(table)
}

func RunAll(
	ctx context.Context,
	sess *migrate.Session,
	impls migrate.Impls,
) error {
	if err := sess.RunPreOpen(ctx, impls); err != nil {
		return err
	}
	return sess.RunPostOpen(ctx, impls)
}

func storeDir(
	t *testing.T,
	h home.Home,
) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(h.Store(), 0o700))
	return h.Store()
}
