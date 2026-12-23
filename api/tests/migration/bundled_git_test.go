//go:build gitBundle

package migration_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/tests/migration"
	corpusplan "github.com/char2cs/crowbar/api/tests/migration/corpus/plan"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

const (
	keptRepo   = "/work/main/alpha"
	cutWindow  = time.Minute
	cutTick    = 20 * time.Millisecond
	viewedPath = "/viewed"
)

func handedOver(
	t *testing.T,
	root string,
) (
	want map[string]string,
	threadID string,
) {
	t.Helper()
	twin := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
	require.NoError(t, twin.Run(t.Context(), t))
	want = map[string]string{}
	for key, value := range twin.Recorder.Values {
		key = strings.ReplaceAll(key, twin.Home.Root(), root)
		if name, moved := strings.CutPrefix(key, "move/"); moved {
			threadID = name[strings.LastIndex(name, "/")+1:]
		}
		kept := strings.Contains(key, keptRepo)
		if kept && strings.HasPrefix(key, "locks/") {
			want[key] = strings.ReplaceAll(string(value), twin.Home.Root(), root)
		}
		if kept && strings.HasPrefix(key, "review/") {
			want[key+viewedPath] = string(value)
		}
	}
	return want, threadID
}

func held(
	t *testing.T,
	u migration.Migration,
) (
	entries map[string]string,
) {
	t.Helper()
	entries = map[string]string{}
	for _, row := range migration.GitStorage(t, u.Home) {
		var entry struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		}
		require.NoError(t, json.Unmarshal([]byte(row), &entry))
		entries[entry.Name] = entry.Value
	}
	return entries
}

func TestBundledGit_TakesOverTheOldStoreAtTheFirstStart(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
	want, threadID := handedOver(t, u.Home.Root())
	require.NotEmpty(t, want)
	require.NotEmpty(t, threadID)
	migration.InitRepository(t, filepath.Join(u.Home.Root(), filepath.FromSlash(keptRepo)))

	c, err := internal.New(t.Context(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(u.Home.Root()))
	require.NoError(t, err)
	defer c.Close()
	require.Nil(t, c.Halt())

	stored := held(t, u)
	for key, value := range want {
		require.Contains(t, stored, key)
		assert.JSONEq(t, value, stored[key], key)
	}
	assert.Zero(t, migration.HandoffRecords(t, u.Home))
	require.Eventually(t, func() bool {
		return strings.Contains(migration.ThreadFolder(t, u.Home, threadID), "/git/feature-cut")
	}, cutWindow, cutTick)
}
