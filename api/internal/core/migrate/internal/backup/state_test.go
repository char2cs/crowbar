package backup

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/disk"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/lock"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

type treeEntry struct {
	Dir     bool
	Content string
	Mode    fs.FileMode
}

func plentyOfDisk(
	_ string,
) (
	uint64,
	error,
) {
	return 1 << 40, nil
}

func diskOf(
	free uint64,
) disk.FreeBytesFunc {
	return func(string) (
		uint64,
		error,
	) {
		return free, nil
	}
}

func readTree(
	tb testing.TB,
	root string,
) (
	out map[string]treeEntry,
) {
	tb.Helper()
	out = map[string]treeEntry{}
	err := filepath.WalkDir(root, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil || path == root {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			out[filepath.ToSlash(rel)] = treeEntry{Dir: true}
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = treeEntry{Content: string(raw), Mode: info.Mode().Perm()}
		return nil
	})
	require.NoError(tb, err)
	return out
}

func readBackup(
	tb testing.TB,
	path string,
) map[string]treeEntry {
	tb.Helper()
	in, err := os.Open(path)
	require.NoError(tb, err)
	defer func() { require.NoError(tb, in.Close()) }()
	zr, err := gzip.NewReader(in)
	require.NoError(tb, err)
	out := map[string]treeEntry{}
	tr := tar.NewReader(zr)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		require.NoError(tb, err)
		if header.Typeflag == tar.TypeDir {
			out[strings.TrimSuffix(header.Name, "/")] = treeEntry{Dir: true}
			continue
		}
		raw, err := io.ReadAll(tr)
		require.NoError(tb, err)
		out[header.Name] = treeEntry{Content: string(raw), Mode: fs.FileMode(header.Mode)}
	}
}

func archived(
	tree map[string]treeEntry,
	prefix string,
) (
	out map[string]treeEntry,
) {
	out = map[string]treeEntry{prefix: {Dir: true}}
	for rel, e := range tree {
		if !e.Dir {
			e.Mode = 0o600
		}
		out[prefix+"/"+rel] = e
	}
	return out
}

func only(
	tree map[string]treeEntry,
	prefix string,
) (
	out map[string]treeEntry,
) {
	out = map[string]treeEntry{}
	for rel, e := range tree {
		if rel == prefix || strings.HasPrefix(rel, prefix+"/") {
			out[rel] = e
		}
	}
	return out
}

func backedUpView(
	tb testing.TB,
	path string,
) string {
	tb.Helper()
	entry, ok := readBackup(tb, path)["state/view.db"]
	require.True(tb, ok, "the backup holds state/view.db")
	return entry.Content
}

func startedRun(
	tb testing.TB,
	h home.Home,
) string {
	tb.Helper()
	line := `{"v":1,"kind":"run.start","run":"run-1","pending":[1]}` + "\n"
	testutil.WriteFile(tb, h, "migrate/ledger.jsonl", line)
	return line
}

func assertNoBackupFor(
	tb testing.TB,
	h home.Home,
	runID string,
) {
	tb.Helper()
	backups := filepath.Join(h.MigrateDir(), "backups")
	assert.NoFileExists(tb, filepath.Join(backups, runID+".tar.gz.partial"))
	assert.NoFileExists(tb, filepath.Join(backups, runID+".tar.gz"))
}

func symlinkOrSkip(
	tb testing.TB,
	target string,
	link string,
) {
	tb.Helper()
	err := os.Symlink(target, link)
	if err != nil && runtime.GOOS == "windows" {
		tb.Skipf("creating a symlink on Windows needs privileges the runner may lack: %v", err)
	}
	require.NoError(tb, err)
}

func TestState_ArchivesTheTreeByteForByteAsOwnerOnly(t *testing.T) {
	h := testutil.FixtureHome(t)
	blob := make([]byte, 256)
	for i := range blob {
		blob[i] = byte(i)
	}
	testutil.WriteFile(t, h, "state/events/a.db", "events database")
	testutil.WriteFile(t, h, "state/events/a.db-wal", "write-ahead log")
	testutil.WriteFile(t, h, "state/content/aa/bb/blob", string(blob))
	testutil.WriteFile(t, h, "state/view.db", "view")
	testutil.WriteFile(t, h, "state/events/.lock", "user data, not the home lock")
	require.NoError(t, os.MkdirAll(filepath.Join(h.State(), "store"), 0o700))
	require.NoError(t, os.Chmod(filepath.Join(h.State(), "view.db"), 0o664))
	startedRun(t, h)
	lock, err := lock.Lock(h)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, lock.Close()) })
	var probed string

	got, err := State(h, "run-1", 0, nil, func(path string) (
		uint64,
		error,
	) {
		probed = path
		return plentyOfDisk(path)
	})

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(h.MigrateDir(), "backups", "run-1.tar.gz"), got.Path)
	assert.Equal(t, int64(len("events database")+len("write-ahead log")+len(blob)+len("view")+len("user data, not the home lock")), got.Bytes)
	info, err := os.Stat(got.Path)
	require.NoError(t, err)
	assert.Equal(t, info.Size(), got.Packed)
	assert.Equal(t, fs.FileMode(0o600), info.Mode().Perm())
	assert.Equal(t, h.Root(), probed)
	want := readTree(t, h.State())
	delete(want, ".lock")
	assert.Equal(t, archived(want, "state"), only(readBackup(t, got.Path), "state"))
	assert.Contains(t, want, "events/.lock")
	assert.Contains(t, want, "store")
	assert.NoFileExists(t, got.Path+".partial")
}

func TestState_HoldsTheLayoutAndLedgerItRewindsWith(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "rows")
	testutil.WriteFile(t, h, "LAYOUT", "3\n")
	ledger := startedRun(t, h)

	got, err := State(h, "run-1", 3, nil, plentyOfDisk)

	require.NoError(t, err)
	assert.Equal(t, map[string]treeEntry{
		"state":                {Dir: true},
		"state/view.db":        {Content: "rows", Mode: 0o600},
		"LAYOUT":               {Content: "3\n", Mode: 0o600},
		"migrate/ledger.jsonl": {Content: ledger, Mode: 0o600},
	}, readBackup(t, got.Path))
}

func TestState_HoldsThePathsAPlanBacksUp(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "rows")
	testutil.WriteFile(t, h, "chats/c1/prompt-requests/p1.json", "journal")
	testutil.WriteFile(t, h, "chats/c1/attachments/a.png", "not input")
	startedRun(t, h)

	got, err := State(h, "run-1", 0, []string{"chats/*/prompt-requests"}, plentyOfDisk)

	require.NoError(t, err)
	assert.Equal(t, map[string]treeEntry{
		"chats/c1/prompt-requests":         {Dir: true},
		"chats/c1/prompt-requests/p1.json": {Content: "journal", Mode: 0o600},
	}, only(readBackup(t, got.Path), "chats"))

	for _, pattern := range []string{"../elsewhere", "state/view.db", "/abs"} {
		_, err := State(h, "run-2", 0, []string{pattern}, plentyOfDisk)
		require.ErrorContains(t, err, "not a path under the home outside state/", pattern)
	}
}

func TestState_EmptyOrMissingStateMakesNoBackup(t *testing.T) {
	t.Run("no state directory", func(t *testing.T) {
		h := testutil.FixtureHome(t)

		got, err := State(h, "run-1", 0, nil, plentyOfDisk)

		require.NoError(t, err)
		assert.Equal(t, Result{}, got)
		assert.NoDirExists(t, h.MigrateDir())
	})

	t.Run("empty state directory", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		require.NoError(t, os.MkdirAll(h.State(), 0o700))

		got, err := State(h, "run-1", 0, nil, plentyOfDisk)

		require.NoError(t, err)
		assert.Equal(t, Result{}, got)
		assert.NoDirExists(t, h.MigrateDir())
	})

	t.Run("only the home lock and empty directories", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		require.NoError(t, os.MkdirAll(filepath.Join(h.State(), "events"), 0o700))
		lock, err := lock.Lock(h)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, lock.Close()) })

		got, err := State(h, "run-1", 0, nil, plentyOfDisk)

		require.NoError(t, err)
		assert.Equal(t, Result{}, got)
		assert.NoDirExists(t, h.MigrateDir())
	})

	t.Run("an empty regular file is still a file", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		testutil.WriteFile(t, h, "state/empty.db", "")
		startedRun(t, h)

		got, err := State(h, "run-1", 0, nil, plentyOfDisk)

		require.NoError(t, err)
		assert.Equal(t, filepath.Join(h.MigrateDir(), "backups", "run-1.tar.gz"), got.Path)
		assert.Equal(t, archived(readTree(t, h.State()), "state"), only(readBackup(t, got.Path), "state"))
	})
}

func TestState_InsufficientDiskLeavesNothingBehind(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/events/a.db", string(make([]byte, 1000)))
	testutil.WriteFile(t, h, "state/view.db", "v")
	before := testutil.TreeSnapshot(t, h)

	_, err := State(h, "run-1", 0, nil, diskOf(1001+headroom-1))

	require.ErrorIs(t, err, errInsufficientDisk)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
	assert.NoDirExists(t, h.MigrateDir())
}

func TestState_AcceptsExactlyTheRequiredHeadroom(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/events/a.db", string(make([]byte, 1000)))
	testutil.WriteFile(t, h, "state/view.db", "v")
	startedRun(t, h)

	got, err := State(h, "run-1", 0, nil, diskOf(1001+headroom))

	require.NoError(t, err)
	assert.Equal(t, int64(1001), got.Bytes)
}

func TestState_AFailingProbeLeavesNothingBehind(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "v")
	probeFailed := errors.New("statfs unavailable")

	_, err := State(h, "run-1", 0, nil, func(string) (
		uint64,
		error,
	) {
		return 0, probeFailed
	})

	require.ErrorIs(t, err, probeFailed)
	assert.NoDirExists(t, h.MigrateDir())
}

func TestState_RejectsAnUnsupportedEntry(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/a.db", "a")
	testutil.WriteFile(t, h, "state/target", "t")
	link := filepath.Join(h.State(), "z-link")
	symlinkOrSkip(t, filepath.Join(h.State(), "target"), link)

	_, err := State(h, "run-1", 0, nil, plentyOfDisk)

	require.ErrorContains(t, err, link)
	require.ErrorContains(t, err, "symlink")
	assertNoBackupFor(t, h, "run-1")
}

func TestState_AnExistingBackupForTheRunFailsBeforeCopying(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/a.db", "a")
	testutil.WriteFile(t, h, "migrate/backups/run-1.tar.gz", "earlier")
	probed := false

	_, err := State(h, "run-1", 0, nil, func(path string) (
		uint64,
		error,
	) {
		probed = true
		return plentyOfDisk(path)
	})

	require.ErrorIs(t, err, fs.ErrExist)
	assert.False(t, probed, "the refusal must come before any space probe or copying")
	raw, err := os.ReadFile(filepath.Join(h.MigrateDir(), "backups", "run-1.tar.gz"))
	require.NoError(t, err)
	assert.Equal(t, "earlier", string(raw))
	assert.NoFileExists(t, filepath.Join(h.MigrateDir(), "backups", "run-1.tar.gz.partial"))
}

func TestState_RejectsARunIDThatIsNotOneSegment(t *testing.T) {
	for _, runID := range []string{"", ".", "..", "a/b", `a\b`, "../escape", "/abs", "run-1.partial"} {
		t.Run(runID, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			testutil.WriteFile(t, h, "state/a.db", "a")
			before := testutil.TreeSnapshot(t, h)

			_, err := State(h, runID, 0, nil, plentyOfDisk)

			require.Error(t, err)
			assert.Equal(t, before, testutil.TreeSnapshot(t, h))
			assert.NoDirExists(t, h.MigrateDir())
		})
	}
}

func TestState_FollowsASymlinkedStateRoot(t *testing.T) {
	h := testutil.FixtureHome(t)
	elsewhere := filepath.Join(filepath.Dir(h.Root()), "other-disk-state")
	for rel, content := range map[string]string{
		"events/a.db":      "events database",
		"content/aa/blob":  "blob bytes",
		"view.db":          "view",
		"events/.lock":     "user data, not the home lock",
		"store/.keep-dirs": "",
	} {
		path := filepath.Join(elsewhere, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}
	symlinkOrSkip(t, elsewhere, h.State())
	startedRun(t, h)
	lock, err := lock.Lock(h)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, lock.Close()) })
	var probed string

	stats, statsErr := measureState(h.State())
	got, err := State(h, "run-1", 0, nil, func(path string) (
		uint64,
		error,
	) {
		probed = path
		return plentyOfDisk(path)
	})

	require.NoError(t, statsErr)
	require.NoError(t, err)
	want := readTree(t, elsewhere)
	delete(want, ".lock")
	assert.Equal(t, archived(want, "state"), only(readBackup(t, got.Path), "state"))
	assert.Equal(t, filepath.Join(h.MigrateDir(), "backups", "run-1.tar.gz"), got.Path)
	assert.Equal(t, h.Root(), probed)
	assert.Equal(t, got.Bytes, stats.Bytes)
	assert.Equal(t, int64(len("events database")+len("blob bytes")+len("view")+len("user data, not the home lock")), stats.Bytes)
}

func TestState_ADanglingStateRootIsAnError(t *testing.T) {
	h := testutil.FixtureHome(t)
	symlinkOrSkip(t, filepath.Join(filepath.Dir(h.Root()), "gone"), h.State())

	_, err := State(h, "run-1", 0, nil, plentyOfDisk)

	require.Error(t, err)
	assert.NoDirExists(t, h.MigrateDir())
}

func TestState_AFileThatCannotBeReadLeavesNothingBehind(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/a.db", "a")
	testutil.WriteFile(t, h, "state/z.db", "z")
	require.NoError(t, os.Chmod(filepath.Join(h.State(), "z.db"), 0o000))

	_, err := State(h, "run-1", 0, nil, plentyOfDisk)

	require.ErrorIs(t, err, fs.ErrPermission)
	assertNoBackupFor(t, h, "run-1")
}
