package local_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
)

const changeDeadline = 10 * time.Second

func queue(
	t *testing.T,
	home string,
	name string,
	content []byte,
) (
	path string,
) {
	t.Helper()
	dir := filepath.Join(home, "incoming")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	return writeFile(t, filepath.Join(dir, name), content)
}

func TestLocalPending_DescribesEachQueuedFile(t *testing.T) {
	home := t.TempDir()
	raw, err := os.ReadFile(packageOf(t))
	require.NoError(t, err)
	sum := sha256.Sum256(raw)
	queue(t, home, queuedPackageName, raw)
	queue(t, home, queuedRequestName, []byte(`{"id":"demo","version":"1.0.0","digest":"abc"}`))
	queue(t, home, "broken.crowbar-ext", []byte("nope"))
	queue(t, home, "uninstall-bad.json", []byte("nope"))
	queue(t, home, "uninstall-id.json", []byte(`{"id":"Bad_Id"}`))

	entries, err := newLocal(home).Pending(t.Context())

	require.NoError(t, err)
	byName := map[string]local.Entry{}
	for _, entry := range entries {
		byName[filepath.Base(entry.Path)] = entry
	}
	require.Len(t, byName, 5)
	pkg := byName[queuedPackageName]
	assert.Equal(t, local.QueuedPackage, pkg.Kind)
	assert.EqualValues(t, "demo", pkg.ID)
	assert.Equal(t, "1.0.0", pkg.Release.Version.String())
	assert.Equal(t, hex.EncodeToString(sum[:]), pkg.Release.Digest)
	require.NoError(t, pkg.Invalid)
	request := byName[queuedRequestName]
	assert.Equal(t, local.QueuedUninstall, request.Kind)
	assert.EqualValues(t, "demo", request.ID)
	assert.Equal(t, "abc", request.Release.Digest)
	require.NoError(t, request.Invalid)
	require.Error(t, byName["broken.crowbar-ext"].Invalid)
	require.Error(t, byName["uninstall-bad.json"].Invalid)
	require.Error(t, byName["uninstall-id.json"].Invalid)
}

func TestLocalPending_OfAnEmptyQueue(t *testing.T) {
	entries, err := newLocal(t.TempDir()).Pending(t.Context())

	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestLocalPending_RefusesACancelledContext(t *testing.T) {
	home := t.TempDir()
	queue(t, home, "a.crowbar-ext", []byte("x"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := newLocal(home).Pending(ctx)

	require.ErrorIs(t, err, context.Canceled)
}

func TestLocalSettlesQueuedFiles(t *testing.T) {
	home := t.TempDir()
	discarded := queue(t, home, "a.crowbar-ext", []byte("x"))
	quarantined := queue(t, home, "b.crowbar-ext", []byte("x"))
	held := newLocal(home)

	require.NoError(t, held.Discard(discarded))
	require.NoError(t, held.Quarantine(quarantined))

	assert.NoFileExists(t, discarded)
	assert.NoFileExists(t, quarantined)
	assert.FileExists(t, filepath.Join(home, "incoming", "failed", "b.crowbar-ext"))
}

func TestLocalChanges_SignalsAQueuedFile(t *testing.T) {
	home := t.TempDir()
	changes := newLocal(home).Changes(t.Context())

	queue(t, home, queuedPackageName, []byte("x"))

	select {
	case _, open := <-changes:
		assert.True(t, open)
	case <-time.After(changeDeadline):
		t.Fatal("no change signalled")
	}
}
