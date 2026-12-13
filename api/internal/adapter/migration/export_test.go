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

func legacyBegin(
	ctx context.Context,
	h home.Home,
	opts migrate.Options,
) (
	*migrate.Session,
	error,
) {
	cat, err := migrate.NewCatalog(legacySteps()...)
	if err != nil {
		return nil, err
	}
	opts.Explain = storesqlite.Explain
	return migrate.Begin(ctx, h, cat, opts)
}

func preOpenImpls() (
	impls migrate.Impls,
) {
	return migrate.Impls{
		StepWorkspacePathsTable: Adopting(StepWorkspacePathsTable, migrate.Impl{
			Apply:  dropWorkspacePaths,
			Verify: verifyWorkspacePaths,
		}),
		StepChatLedger:    Impl(),
		StepLedgerLayout:  {Apply: recordLayout},
		StepRetireLegacy:  RetireImpl(),
		StepOwnerOnly:     {Apply: narrowOwnerOnly},
		StepCheckoutReach: {Apply: reachCheckouts},
	}
}

func bootLegacy(
	t *testing.T,
	h home.Home,
) *migrate.Session {
	t.Helper()
	sess, err := legacyBegin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })
	require.NoError(t, sess.RunPreOpen(context.Background(), preOpenImpls()))
	return sess
}

func finishLegacy(
	t *testing.T,
	sess *migrate.Session,
) {
	t.Helper()
	noop := migrate.Impl{Apply: recordLayout}
	impls := migrate.Impls{
		StepProjectHomes: noop, StepChatTypes: noop, StepChatProviders: noop, StepHookDeliveries: noop,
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
