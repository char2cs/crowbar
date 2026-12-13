package migration_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal"
	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/tests/migration"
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
	c legacy.ReportCounts,
) tallies {
	return tallies{c.Threads, c.Folders, c.Placements, c.Rehung, c.Skipped, c.Flattened}
}

func TestMigration_CountsMatchBeforeAndAfter(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), migration.CorpusSpec{Seed: corpusSeed, Threads: smallThreads})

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
	u := migration.NewMigration(t, t.TempDir(), migration.CorpusSpec{Seed: corpusSeed, Threads: smallThreads})
	before := digest(t, u.Home.Root())

	require.NoError(t, u.Run(t.Context(), t))

	after := digest(t, u.Home.Root())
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
	u := migration.NewMigration(t, t.TempDir(), migration.CorpusSpec{Seed: corpusSeed, Threads: smallThreads})

	require.NoError(t, u.Run(t.Context(), t))

	agents := filepath.Join(u.Home.Root(), "state", "store", "agents.db")
	refs := "SELECT COUNT(*) FROM chat_ledger WHERE INSTR(CAST(body AS TEXT), ?) > 0"
	assert.Zero(t, count(t, agents, refs, chatsDir+"/"))
	assert.Equal(t, u.Want.Attachments, count(t, agents, refs, threadsDir+"/"))
}

func lockOverrides(
	t *testing.T,
	r *migration.Recorder,
) (
	locked int,
) {
	t.Helper()
	for _, key := range r.Keys(migration.HandoffPrefix + migration.HandoffLocks) {
		var lock legacy.HandoffLock
		require.NoError(t, json.Unmarshal(r.Values[strings.TrimPrefix(key, migration.HandoffPrefix)], &lock))
		if lock.LockOverride != nil && *lock.LockOverride {
			locked++
		}
	}
	return locked
}

func TestMigration_HandsOverWhatOwnersNeed(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), migration.CorpusSpec{Seed: corpusSeed, Threads: smallThreads})

	require.NoError(t, u.Run(t.Context(), t))

	assert.GreaterOrEqual(t, lockOverrides(t, u.Recorder), u.Want.ImportLocked)
	assert.Len(t, u.Recorder.Keys(migration.HandoffPrefix+migration.HandoffMoves), u.Want.PendingBranchOuts)
	assert.Len(t, u.Recorder.Keys("operation:failed:"), u.Want.FailedOperations)
	assert.Len(t, u.Recorder.Keys("drop-legacy"), 1)
}

func TestMigration_ResumesAfterAKillAtEachWrite(t *testing.T) {
	clean := migration.NewMigration(t, t.TempDir(), migration.CorpusSpec{Seed: corpusSeed, Threads: smallThreads})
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
			u := migration.NewMigration(t, t.TempDir(), migration.CorpusSpec{Seed: corpusSeed, Threads: smallThreads})
			u.Recorder.KillAt = tt.at(clean.Recorder.Seen)

			var halt *migrate.Halt
			require.ErrorAs(t, u.Run(t.Context(), t), &halt)
			require.ErrorContains(t, halt, migration.ErrKilled.Error())
			require.NoError(t, u.Run(t.Context(), t))

			assert.Equal(t, clean.Keys(), u.Keys())
			assert.Empty(t, writtenTwice(u.Recorder))
		})
	}
}

func writtenTwice(
	r *migration.Recorder,
) (
	keys []string,
) {
	for key, n := range r.Puts {
		if n > 1 && !strings.HasPrefix(key, migration.HandoffPrefix) {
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
	u := migration.NewMigration(t, t.TempDir(), migration.CorpusSpec{Seed: corpusSeed, Threads: smallThreads})
	u.Recorder.KillAt = 10

	var halt *migrate.Halt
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
	u := migration.NewMigration(t, t.TempDir(), migration.CorpusSpec{Seed: corpusSeed, Threads: smallThreads})
	before := digest(t, u.Home.Root())
	require.NoError(t, u.Run(t.Context(), t))

	restoreBackup(t, u)

	after := digest(t, u.Home.Root())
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
	u := migration.NewMigration(t, memoryDir(t), migration.CorpusSpec{Seed: corpusSeed, Threads: bigThreads})
	ctx, cancel := context.WithTimeout(t.Context(), budget())
	defer cancel()

	started := time.Now()
	require.NoError(t, u.Run(ctx, t))

	assert.Less(t, time.Since(started), budget(), "%d threads", bigThreads)
	assert.Equal(t, expected(u), talliesOf(u.Reported(t)))
}

func boot(
	t *testing.T,
	u migration.Migration,
) {
	t.Helper()
	c, err := internal.New(t.Context(), "tcp://127.0.0.1:0", nil, internal.WithHomeDir(u.Home.Root()))
	require.NoError(t, err)
	defer c.Close()
	require.Nil(t, c.Halt())
}

func TestMigration_BootRunsTheCorpusThroughTheRealStores(t *testing.T) {
	u := migration.NewMigration(t, t.TempDir(), migration.CorpusSpec{Seed: corpusSeed, Threads: smallThreads})
	before := digest(t, u.Home.Root())

	boot(t, u)

	assert.Equal(t, expected(u), talliesOf(u.Reported(t)))
	reported := talliesOf(u.Reported(t))
	state := digest(t, filepath.Join(u.Home.Root(), "migrate"))
	boot(t, u)
	assert.Equal(t, reported, talliesOf(u.Reported(t)))
	assert.Equal(t, state, digest(t, filepath.Join(u.Home.Root(), "migrate")))
	restoreBackup(t, u)
	after := digest(t, u.Home.Root())
	for rel, sum := range before {
		assert.Equal(t, sum, after[rel], rel)
	}
}
