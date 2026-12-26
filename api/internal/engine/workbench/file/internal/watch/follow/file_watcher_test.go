package follow_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/follow"
)

const emitBound = 10 * time.Second

func followFile(
	t *testing.T,
	path string,
) (changes chan filechange.Type) {
	t.Helper()
	changes = make(chan filechange.Type, 64)
	w := follow.NewFile(path, func(change filechange.Type) { changes <- change })
	require.NoError(t, w.Start(t.Context()))
	t.Cleanup(w.Stop)
	return changes
}

func nextChange(
	t *testing.T,
	changes <-chan filechange.Type,
) filechange.Type {
	t.Helper()
	select {
	case change := <-changes:
		return change
	case <-time.After(emitBound):
		require.FailNow(t, "no change reported", "within %v", emitBound)
		return ""
	}
}

func writeFile(
	t *testing.T,
	path string,
	text string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
}

func TestFileWatcher_ReportsAnInPlaceWrite(t *testing.T) {
	a := filepath.Join(t.TempDir(), "a.md")
	writeFile(t, a, "v1\n")
	changes := followFile(t, a)

	f, err := os.OpenFile(a, os.O_APPEND|os.O_WRONLY, 0o600)
	require.NoError(t, err)
	_, err = f.WriteString("v2\n")
	require.NoError(t, err)
	require.NoError(t, f.Close())

	assert.Equal(t, filechange.Modified, nextChange(t, changes))
}

func TestFileWatcher_AtomicReplaceIsCreated(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	writeFile(t, a, "v1\n")
	changes := followFile(t, a)

	tmp := filepath.Join(dir, ".a.md.tmp")
	writeFile(t, tmp, "v2\n")
	require.NoError(t, os.Rename(tmp, a))

	assert.Equal(t, filechange.Created, nextChange(t, changes))
}

func TestFileWatcher_DeleteThenRecreate(t *testing.T) {
	a := filepath.Join(t.TempDir(), "a.md")
	writeFile(t, a, "v1\n")
	changes := followFile(t, a)

	require.NoError(t, os.Remove(a))
	assert.Equal(t, filechange.Deleted, nextChange(t, changes))

	writeFile(t, a, "back\n")
	assert.Equal(t, filechange.Created, nextChange(t, changes))
}

func TestFileWatcher_IgnoresSiblingsAndSubdirectories(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	writeFile(t, a, "v1\n")
	require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o700))
	changes := followFile(t, a)

	writeFile(t, filepath.Join(dir, "b.md"), "b\n")
	writeFile(t, filepath.Join(dir, "a.md.bak"), "bak\n")
	writeFile(t, filepath.Join(dir, "sub", "c.md"), "c\n")
	writeFile(t, a, "v2\n")

	assert.Equal(t, filechange.Modified, nextChange(t, changes), "the first change reported is a.md's own")
}

func TestFileWatcher_WatchesAPathThatDoesNotExistYet(t *testing.T) {
	a := filepath.Join(t.TempDir(), "a.md")
	changes := followFile(t, a)

	writeFile(t, a, "new\n")

	assert.Equal(t, filechange.Created, nextChange(t, changes))
}

func TestFileWatcher_FollowsTheFileAcrossItsDirectoryBeingRecreated(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "notes")
	require.NoError(t, os.Mkdir(dir, 0o700))
	a := filepath.Join(dir, "a.md")
	writeFile(t, a, "v1\n")
	changes := followFile(t, a)

	require.NoError(t, os.RemoveAll(dir))
	require.NoError(t, os.Mkdir(dir, 0o700))
	writeFile(t, a, "back\n")

	change := nextChange(t, changes)
	for change == filechange.Deleted {
		change = nextChange(t, changes)
	}
	assert.Equal(t, filechange.Created, change)
}

func TestFileWatcher_EmitsNothingAfterStop(t *testing.T) {
	a := filepath.Join(t.TempDir(), "a.md")
	writeFile(t, a, "v1\n")
	stopped := make(chan struct{})
	w := follow.NewFile(a, func(filechange.Type) {
		select {
		case <-stopped:
			t.Error("emit after Stop returned")
		default:
		}
	})
	require.NoError(t, w.Start(t.Context()))
	writeFile(t, a, "v2\n")

	w.Stop()
	close(stopped)
	writeFile(t, a, "v3\n")
	w.Stop()
}

func TestFileWatcher_SiblingChurnHoldsDescriptorsAndEmitsNothing(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	writeFile(t, a, "v1\n")
	changes := followFile(t, a)
	before := openDescriptors(t)

	for i := range 1000 {
		sibling := filepath.Join(dir, fmt.Sprintf("s%d.md", i))
		writeFile(t, sibling, "x")
		require.NoError(t, os.Remove(sibling))
	}
	writeFile(t, a, "v2\n")

	assert.Equal(t, filechange.Modified, nextChange(t, changes), "the first change reported is a.md's own")
	assert.Equal(t, before, openDescriptors(t))
}

func openDescriptors(
	t *testing.T,
) int {
	t.Helper()
	f, err := os.Open("/dev/fd")
	require.NoError(t, err)
	defer func() { _ = f.Close() }()
	names, err := f.Readdirnames(-1)
	require.NoError(t, err)
	return len(names)
}

type eventSink chan filechange.Event

func (s eventSink) OnFileChange(
	_ context.Context,
	evt filechange.Event,
) {
	select {
	case s <- evt:
	default:
	}
}

func TestNewFile_HostFollowsRealFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "doc.md")
	writeFile(t, path, "a")
	sink := make(eventSink, 1)
	host := watch.NewHost(t.Context(), sink, follow.NewFile)
	t.Cleanup(host.Close)
	require.NoError(t, host.Watch(path))

	writeFile(t, path, "b")

	select {
	case evt := <-sink:
		assert.Equal(t, path, evt.Path)
		assert.Equal(t, document.AuthorityHost, evt.Authority)
	case <-time.After(emitBound):
		t.Fatal("no change reported")
	}
}
