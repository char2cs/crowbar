package migration

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

type recordedHandoff struct {
	keys []string
}

func (r *recordedHandoff) Put(
	_ context.Context,
	key string,
	_ []byte,
) error {
	r.keys = append(r.keys, key)
	return nil
}

func writeHandedOffLegacy(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	execViewDB(t, h, "CREATE TABLE repositories (id TEXT PRIMARY KEY, project_id TEXT, name TEXT, path TEXT, default_branch TEXT);"+
		"INSERT INTO repositories (id, project_id, name, path) VALUES ('r1','p1','Repo','/repo')")
	require.NoError(t, os.MkdirAll(h.Store(), storeDirMode))
	db, err := storesqlite.OpenDB(filepath.Join(h.Store(), workspaceDBFile))
	require.NoError(t, err)
	require.NoError(t, db.Exec(
		"CREATE TABLE read_workspaces (id TEXT PRIMARY KEY, data BLOB);"+
			`INSERT INTO read_workspaces VALUES ('w1', '{"id":"w1","repoId":"r1","branch":"main","lockOverride":true}')`).Error)
	require.NoError(t, closeDB(db))
}

func applyHandoff(
	t *testing.T,
	h home.Home,
	store *recordedHandoff,
) (
	migrate.Counts,
	error,
) {
	t.Helper()
	impl := Impls(ImplArgs{Handoff: store})[StepHandOff]
	return impl.Apply(t.Context(), migrate.Env{Home: h, Log: slog.Default()}, nil)
}

func TestHandoffStep_AHomeWithoutALegacyStoreHandsNothingOff(t *testing.T) {
	h := testutil.FixtureHome(t)
	store := &recordedHandoff{}

	counts, err := applyHandoff(t, h, store)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, store.keys)
}

func TestHandoffStep_HandsTheLockOverrideOfTheLegacyStoreToGit(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeHandedOffLegacy(t, h)
	store := &recordedHandoff{}

	counts, err := applyHandoff(t, h, store)

	require.NoError(t, err)
	assert.Equal(t, []string{handoffLockPrefix + "repo:/repo/branch:main"}, store.keys)
	assert.Equal(t, int64(1), counts[handoffLocks])
}
