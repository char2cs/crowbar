package migration_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/glebarez/go-sqlite"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration"
)

const (
	smallThreads = 120
	bigThreads   = 10000
)

func generated(
	t *testing.T,
	spec migration.CorpusSpec,
) (
	home string,
	counts migration.CorpusCounts,
) {
	t.Helper()
	home = t.TempDir()
	counts, err := migration.GenerateCorpus(t.Context(), home, spec)
	require.NoError(t, err)
	return home, counts
}

func smallCorpus(
	t *testing.T,
) (
	home string,
	counts migration.CorpusCounts,
) {
	t.Helper()
	return generated(t, migration.CorpusSpec{Seed: 1, Threads: smallThreads})
}

func stateFile(
	home string,
	parts ...string,
) string {
	return filepath.Join(append([]string{home, "state"}, parts...)...)
}

func texts(
	t *testing.T,
	path string,
	query string,
) (
	values []string,
) {
	t.Helper()
	rows, err := openRead(t, path).QueryContext(t.Context(), query)
	require.NoError(t, err)
	for rows.Next() {
		var value string
		require.NoError(t, rows.Scan(&value))
		values = append(values, value)
	}
	require.NoError(t, rows.Err())
	require.NoError(t, rows.Close())
	return values
}

func openRead(
	t *testing.T,
	path string,
) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

func count(
	t *testing.T,
	path string,
	query string,
	args ...any,
) (
	n int,
) {
	t.Helper()
	require.NoError(t, openRead(t, path).QueryRowContext(t.Context(), query, args...).Scan(&n))
	return n
}

func digest(
	t *testing.T,
	home string,
) (
	sums map[string]string,
) {
	t.Helper()
	sums = map[string]string{}
	err := filepath.WalkDir(home, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		return recordDigest(home, path, sums)
	})
	require.NoError(t, err)
	return sums
}

func recordDigest(
	home string,
	path string,
	sums map[string]string,
) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	rel, err := filepath.Rel(home, path)
	sums[rel] = hex.EncodeToString(sum[:])
	return err
}

func TestGenerateCorpus(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		first migration.CorpusSpec
		again migration.CorpusSpec
		same  bool
	}{
		{"same seed", migration.CorpusSpec{Seed: 7, Threads: smallThreads}, migration.CorpusSpec{Seed: 7, Threads: smallThreads}, true},
		{"other seed", migration.CorpusSpec{Seed: 7, Threads: smallThreads}, migration.CorpusSpec{Seed: 8, Threads: smallThreads}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			firstCounts, err := migration.GenerateCorpus(t.Context(), home, tc.first)
			require.NoError(t, err)
			before := digest(t, home)
			require.NoError(t, os.RemoveAll(home))
			againCounts, err := migration.GenerateCorpus(t.Context(), home, tc.again)
			require.NoError(t, err)
			require.Equal(t, tc.same, equalDigest(before, digest(t, home)))
			require.Equal(t, firstCounts, againCounts)
		})
	}
}

func equalDigest(
	left map[string]string,
	right map[string]string,
) bool {
	if len(left) != len(right) {
		return false
	}
	for name, sum := range left {
		if right[name] != sum {
			return false
		}
	}
	return true
}

func TestGenerateCorpusScalesByThreads(t *testing.T) {
	t.Parallel()
	home, counts := generated(t, migration.CorpusSpec{Seed: 2, Threads: bigThreads})
	require.Equal(t, bigThreads, counts.Threads)
	require.Equal(t, bigThreads, count(t, filepath.Join(home, "state", "store", "agent_chat.db"), "SELECT COUNT(*) FROM agent_chats_read")-counts.Skipped)
}

type storedEvent struct {
	Name    string `json:"event_name"`
	Version int64  `json:"version"`
	Schema  int    `json:"schema_version"`
	Patches []struct {
		Op    string          `json:"op"`
		Path  string          `json:"path"`
		Value json.RawMessage `json:"value"`
	} `json:"patches"`
}

func storedEvents(
	t *testing.T,
	path string,
) (
	events []storedEvent,
) {
	t.Helper()
	for _, data := range texts(t, path, "SELECT CAST(data AS TEXT) FROM events ORDER BY aggregate_id, version") {
		var event storedEvent
		require.NoError(t, json.Unmarshal([]byte(data), &event))
		events = append(events, event)
	}
	return events
}

func patchedField(
	t *testing.T,
	event storedEvent,
	path string,
) map[string]json.RawMessage {
	t.Helper()
	for _, patch := range event.Patches {
		if patch.Path != path {
			continue
		}
		var field map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(patch.Value, &field))
		return field
	}
	return nil
}
