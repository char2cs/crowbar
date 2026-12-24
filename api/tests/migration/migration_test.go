package migration_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal"
	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/dbfile"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
	"github.com/char2cs/crowbar/api/tests/migration"
	corpusplan "github.com/char2cs/crowbar/api/tests/migration/corpus/plan"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
	"github.com/char2cs/crowbar/api/tests/migration/destination"
	"github.com/char2cs/crowbar/api/tests/migration/world"
)

const (
	migrationBudget = 30 * time.Second
	corpusSeed      = 1
	raceSlowdown    = 10
	chatsDir        = "chats"
	threadsDir      = "threads"
	attachmentsDir  = "attachments"
	relayDir        = "relay"
	terminalDir     = "terminal"
	bufferSuffix    = ".buf"
	sharedMemory    = "/dev/shm"
)

type tallies struct {
	Threads, Folders, Placements, Rehung, Skipped, Flattened int64
}

func expected(
	u migration.Migration,
) tallies {
	return tallies{
		Threads:    int64(u.Want.Threads),
		Folders:    int64(u.Want.Folders + u.Want.UserFolders),
		Placements: int64(u.Want.Placements),
		Rehung:     int64(u.Want.Rehung),
		Skipped:    int64(u.Want.Skipped + u.Want.DroppedOrphans),
		Flattened:  int64(u.Want.Flattened),
	}
}

func talliesOf(
	c world.ReportCounts,
) tallies {
	return tallies{c.Threads, c.Folders, c.Placements, c.Rehung, c.Skipped, c.Flattened}
}

func TestMigration_CountsMatchBeforeAndAfter(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})

	require.NoError(t, u.Run(t.Context(), t))

	assert.Equal(t, expected(u), talliesOf(u.Reported(t)))
}

type fileMove struct {
	kind string
	to   string
	kept bool
}

func moveOf(
	rel string,
) (
	move fileMove,
	ok bool,
) {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	switch {
	case len(parts) == 4 && parts[0] == chatsDir && parts[2] == attachmentsDir:
		return fileMove{kind: attachmentsDir, to: path.Join(threadsDir, parts[1], parts[2], parts[3]), kept: true}, true
	case len(parts) == 4 && parts[0] == chatsDir && parts[2] == relayDir:
		return fileMove{kind: relayDir, to: path.Join(threadsDir, parts[1], parts[2], parts[3])}, true
	case strings.HasSuffix(rel, bufferSuffix):
		chat, file := parts[len(parts)-3], parts[len(parts)-1]
		return fileMove{kind: terminalDir, to: path.Join(threadsDir, chat, terminalDir, file)}, true
	}
	return fileMove{}, false
}

func TestMigration_ThreadDataSurvivesTheMove(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
	before := probe.Digest(t, u.Home.Root())

	require.NoError(t, u.Run(t.Context(), t))

	after := probe.Digest(t, u.Home.Root())
	seen := map[string]int{}
	for rel, sum := range before {
		move, ok := moveOf(rel)
		if !ok {
			continue
		}
		seen[move.kind]++
		assert.Equal(t, sum, after[move.to], "%s reads through %s", rel, move.to)
		assert.Equal(t, move.kept, after[rel] == sum, "%s kept=%v", rel, move.kept)
	}
	assert.Equal(t, map[string]int{
		attachmentsDir: u.Want.Attachments,
		relayDir:       u.Want.RelayFiles,
		terminalDir:    u.Want.TerminalBuffers,
	}, seen)
}

func TestMigration_TranscriptsPointAtThreads(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})

	require.NoError(t, u.Run(t.Context(), t))

	agents := filepath.Join(u.Home.Root(), "state", "store", "agents.db")
	refs := "SELECT COUNT(*) FROM chat_ledger WHERE INSTR(CAST(body AS TEXT), ?) > 0"
	assert.Zero(t, probe.Count(t, agents, refs, chatsDir+"/"))
	assert.Equal(t, u.Want.Attachments, probe.Count(t, agents, refs, threadsDir+"/"))
}

const splitViewDBStep = 17

func lockOverrides(
	t *testing.T,
	r *destination.Recorder,
) (
	locked int,
) {
	t.Helper()
	for _, key := range r.Keys(destination.HandoffPrefix + destination.HandoffLocks) {
		var lock struct {
			LockOverride *bool `json:"lockOverride"`
		}
		require.NoError(t, json.Unmarshal(r.Values[strings.TrimPrefix(key, destination.HandoffPrefix)], &lock))
		if lock.LockOverride != nil && *lock.LockOverride {
			locked++
		}
	}
	return locked
}

func TestMigration_HandsOverWhatOwnersNeed(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})

	require.NoError(t, u.Run(t.Context(), t))

	assert.GreaterOrEqual(t, lockOverrides(t, u.Recorder), u.Want.ImportLocked)
	assert.Len(t, u.Recorder.Keys(destination.HandoffPrefix+destination.HandoffMoves), u.Want.PendingBranchOuts)
	assert.Len(t, u.Recorder.Keys("operation:failed:"), u.Want.FailedOperations)
	assert.Len(t, u.Recorder.Keys("drop-legacy"), 1)
}

func TestMigration_ResumesAfterAKillAtEachWrite(t *testing.T) {
	clean := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
	require.NoError(t, clean.Run(t.Context(), t))
	cases := []struct {
		name string
		at   func(total int) int
	}{
		{"first write", func(int) int { return 1 }},
		{"second write", func(int) int { return 2 }},
		{"a quarter in", func(total int) int { return total / 4 }},
		{"halfway", func(total int) int { return total / 2 }},
		{"three quarters in", func(total int) int { return total - total/4 }},
		{"last write", func(total int) int { return total }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
			u.Recorder.KillAt = tt.at(clean.Recorder.Seen)

			var halt *migratehalt.Halt
			require.ErrorAs(t, u.Run(t.Context(), t), &halt)
			require.ErrorContains(t, halt, destination.ErrKilled.Error())
			require.NoError(t, u.Run(t.Context(), t))

			assert.Equal(t, clean.Keys(), u.Keys())
			assert.Empty(t, writtenTwice(u.Recorder))
		})
	}
}

func writtenTwice(
	r *destination.Recorder,
) (
	keys []string,
) {
	for key, n := range r.Puts {
		if n > 1 && !strings.HasPrefix(key, destination.HandoffPrefix) {
			keys = append(keys, key)
		}
	}
	return keys
}

func fileSum(
	t *testing.T,
	file string,
) [sha256.Size]byte {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	return sha256.Sum256(data)
}

func TestMigration_AFailingStepHaltsAndLeavesTheBackupUntouched(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
	u.Recorder.KillAt = 10

	var halt *migratehalt.Halt
	require.ErrorAs(t, u.Run(t.Context(), t), &halt)

	require.NotNil(t, halt.Step)
	require.NotEmpty(t, halt.Backup)
	held := fileSum(t, halt.Backup)
	require.NoError(t, u.Run(t.Context(), t))
	assert.Equal(t, held, fileSum(t, halt.Backup))
}

func restoreBackup(
	t *testing.T,
	u migration.Migration,
) {
	t.Helper()
	archives, err := filepath.Glob(filepath.Join(u.Home.Root(), "migrate", "backups", "*.tar.gz"))
	require.NoError(t, err)
	require.Len(t, archives, 1)
	require.NoError(t, os.RemoveAll(filepath.Join(u.Home.Root(), "state")))
	out, err := exec.CommandContext(t.Context(), "tar", "-xzf", archives[0], "-C", u.Home.Root()).CombinedOutput()
	require.NoError(t, err, string(out))
}

func TestMigration_TheBackupRestoresTheHome(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
	before := probe.Digest(t, u.Home.Root())
	require.NoError(t, u.Run(t.Context(), t))

	restoreBackup(t, u)

	after := probe.Digest(t, u.Home.Root())
	for rel, sum := range before {
		assert.Equal(t, sum, after[rel], rel)
	}
}

func memoryDir(
	t *testing.T,
) string {
	t.Helper()
	if info, err := os.Stat(sharedMemory); err == nil && info.IsDir() {
		t.Setenv("TMPDIR", sharedMemory)
	}
	return t.TempDir()
}

func budget() time.Duration {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return migrationBudget
	}
	for _, setting := range info.Settings {
		if setting.Key == "-race" && setting.Value == "true" {
			return migrationBudget * raceSlowdown
		}
	}
	return migrationBudget
}

func TestMigration_TenThousandThreadsWithinTheBudget(t *testing.T) {
	u := migration.NewMigration(t, memoryDir(t), corpusplan.Spec{Seed: corpusSeed, Threads: probe.BigThreads})
	ctx, cancel := context.WithTimeout(t.Context(), budget())
	defer cancel()

	started := time.Now()
	require.NoError(t, u.Run(ctx, t))

	assert.Less(t, time.Since(started), budget(), "%d threads", probe.BigThreads)
	assert.Equal(t, expected(u), talliesOf(u.Reported(t)))
}

func boot(
	t *testing.T,
	u migration.Migration,
) {
	t.Helper()
	c, err := internal.New(t.Context(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(u.Home.Root()))
	require.NoError(t, err)
	defer c.Close()
	require.Nil(t, c.Halt())
}

func parentLabel(
	t *testing.T,
	h home.Home,
	label string,
) string {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(h.Store(), "folder.db"))
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	var parent string
	require.NoError(t, db.QueryRowContext(t.Context(),
		"SELECT above.label FROM folders f JOIN folders above ON above.id = f.parent WHERE f.label = ?", label,
	).Scan(&parent))
	return parent
}

func TestMigration_BootRunsTheCorpusThroughTheRealStores(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
	before := probe.Digest(t, u.Home.Root())

	boot(t, u)

	assert.Equal(t, "Kept inside", parentLabel(t, u.Home, "feature/kept-inside"))
	assert.Equal(t, "feature/plain", parentLabel(t, u.Home, "Kept inside"))
	assert.Equal(t, expected(u), talliesOf(u.Reported(t)))
	cat, err := legacy.Catalog()
	require.NoError(t, err)
	plan, err := migrate.Inspect(t.Context(), u.Home, cat, legacy.Implemented, migrateapply.Options{})
	require.NoError(t, err)
	assert.Empty(t, plan.Steps)
	reported := talliesOf(u.Reported(t))
	state := probe.Digest(t, filepath.Join(u.Home.Root(), "migrate"))
	boot(t, u)
	assert.Equal(t, reported, talliesOf(u.Reported(t)))
	assert.Equal(t, state, probe.Digest(t, filepath.Join(u.Home.Root(), "migrate")))
	restoreBackup(t, u)
	after := probe.Digest(t, u.Home.Root())
	for rel, sum := range before {
		assert.Equal(t, sum, after[rel], rel)
	}
}

func splitTargets() []string {
	return []string{"space.db", "client.db", "terminal.db", "agents.db"}
}

func splitSources() []string {
	return []string{
		"state/view.db",
		"state/events/agent_chat.db",
		"state/events/agent_chat_snapshots.db",
		"state/store/agent_chat.db",
		"state/store/chat_ledger.db",
	}
}

func shapes(
	t *testing.T,
	files []string,
) (
	found map[string]map[string][]string,
) {
	t.Helper()
	found = map[string]map[string][]string{}
	for _, file := range files {
		if _, err := os.Stat(file); err != nil {
			continue
		}
		found[filepath.Base(file)] = shapesOf(t, file)
	}
	return found
}

func shapesOf(
	t *testing.T,
	file string,
) (
	tables map[string][]string,
) {
	t.Helper()
	db, err := sql.Open(sqlite.DriverName, dbfile.ReadOnlyDSN(file))
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	rows, err := db.QueryContext(t.Context(), "SELECT m.name, c.name FROM sqlite_master m JOIN pragma_table_info(m.name) c WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%'")
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	tables = map[string][]string{}
	for rows.Next() {
		var table, column string
		require.NoError(t, rows.Scan(&table, &column))
		tables[table] = append(tables[table], column)
	}
	require.NoError(t, rows.Err())
	return tables
}

func inDir(
	dir string,
	rels []string,
) (
	paths []string,
) {
	for _, rel := range rels {
		paths = append(paths, filepath.Join(dir, filepath.FromSlash(rel)))
	}
	return paths
}

func TestMigration_SplitRoutesNeverLandOnATableAnOwnerCreated(t *testing.T) {
	fresh, err := home.At(t.TempDir())
	require.NoError(t, err)
	c, err := internal.New(t.Context(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(fresh.Root()))
	require.NoError(t, err)
	c.Close()
	owners := shapes(t, inDir(fresh.Store(), splitTargets()))
	require.Len(t, owners, len(splitTargets()))
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
	legacyShapes := map[string][]string{}
	for _, tables := range shapes(t, inDir(u.Home.Root(), splitSources())) {
		maps.Copy(legacyShapes, tables)
	}

	boot(t, u)

	carried := migratetest.Applied(t, u.Home)[splitViewDBStep]
	require.NotEmpty(t, carried)
	for table := range carried[0] {
		assertSameShape(t, owners, table, legacyShapes[table])
	}
}

func assertSameShape(
	t *testing.T,
	owners map[string]map[string][]string,
	table string,
	legacyShape []string,
) {
	t.Helper()
	for file, created := range owners {
		if ownerShape, collides := created[table]; collides {
			assert.ElementsMatch(t, ownerShape, legacyShape, "the split routes %s into %s, a table its owner created with another shape", table, file)
		}
	}
}

func TestMigration_BootCarriesEveryTerminalSessionToItsThread(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), corpusplan.Spec{Seed: corpusSeed, Threads: probe.SmallThreads})
	require.Positive(t, u.Want.TerminalThreads)

	boot(t, u)

	db, err := sql.Open(sqlite.DriverName, dbfile.ReadOnlyDSN(filepath.Join(u.Home.Store(), "terminal.db")))
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	var rows int
	require.NoError(t, db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM terminal_sessions WHERE thread_id <> '' AND state = 'suspended'").Scan(&rows))
	assert.Equal(t, u.Want.TerminalThreads, rows)
}
