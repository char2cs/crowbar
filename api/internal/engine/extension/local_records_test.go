package extension_test

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	glebarez "github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func seedDatabase(
	t *testing.T,
	path string,
	table string,
	records ...registry.Record,
) {
	t.Helper()
	db, err := sql.Open(glebarez.DriverName, path)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE TABLE "+table+" (key TEXT PRIMARY KEY, body BLOB)")
	require.NoError(t, err)
	for _, held := range records {
		body, err := json.Marshal(held)
		require.NoError(t, err)
		_, err = db.ExecContext(t.Context(), "INSERT INTO "+table+" (key, body) VALUES (?, ?)", held.ID.String(), body)
		require.NoError(t, err)
	}
	require.NoError(t, db.Close())
}

type recordsCase struct {
	name    string
	table   string
	garbage bool
	seeded  []registry.Record
	want    []registry.Record
	fails   bool
}

func TestLocalRecords(t *testing.T) {
	enabled := registry.Record{ID: "quill", Desired: "enabled", State: "idle", Current: registry.Release{Version: "1.2.0", Digest: "d1"}}
	disabled := registry.Record{ID: "demo", Desired: "disabled", State: "off", Current: registry.Release{Version: "1.0.0", Digest: "d2"}}
	tests := []recordsCase{
		{name: "no database yet"},
		{name: "a database without the records table", table: "other"},
		{name: "every record the engine keeps", table: "registry_records", seeded: []registry.Record{enabled, disabled}, want: []registry.Record{disabled, enabled}},
		{name: "a file that is not a database", garbage: true, fails: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c recordsCase) check(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "extension.db")
	if c.table != "" {
		seedDatabase(t, path, c.table, c.seeded...)
	}
	if c.garbage {
		require.NoError(t, os.WriteFile(path, []byte("not sqlite at all, not even close"), 0o600))
	}

	got, err := newLocal(home).Records(t.Context())

	require.Equal(t, c.fails, err != nil)
	require.Equal(t, c.want, got)
}

func TestLocalRecordsLeavesTheDatabaseUntouched(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "extension.db")
	seedDatabase(t, path, "registry_records", registry.Record{ID: "demo"})
	before, err := os.ReadFile(path)
	require.NoError(t, err)

	_, err = newLocal(home).Records(t.Context())

	require.NoError(t, err)
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.Equal(t, []string{"extension.db"}, dirNames(t, home))
}

func dirNames(
	t *testing.T,
	dir string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
