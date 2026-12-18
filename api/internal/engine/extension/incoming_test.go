package extension_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/local"
)

var (
	_ extensionlife.QueueFiles   = (*extension.Incoming)(nil)
	_ extensionlife.QueueSettler = (*extension.Incoming)(nil)
	_ extensionlife.QueueChanges = (*extension.Incoming)(nil)
)

const (
	queuedPackageName = "demo-1.0.0.crowbar-ext"
	queuedRequestName = "uninstall-demo.json"
	changeDeadline    = 10 * time.Second
)

func (r *rig) queue(
	t *testing.T,
	name string,
	content []byte,
) (
	path string,
) {
	t.Helper()
	dir := filepath.Join(r.home, "incoming")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	path = filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

func TestIncomingPendingDescribesEachQueuedFile(t *testing.T) {
	r := newRig(t)
	raw, err := os.ReadFile(packageOf(t))
	require.NoError(t, err)
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])
	r.queue(t, queuedPackageName, raw)
	r.queue(t, queuedRequestName, []byte(`{"id":"demo","version":"1.0.0","digest":"abc"}`))
	r.queue(t, "broken.crowbar-ext", []byte("nope"))
	r.queue(t, "uninstall-bad.json", []byte("nope"))
	r.queue(t, "uninstall-id.json", []byte(`{"id":"Bad_Id"}`))

	entries, err := extension.NewIncoming(r.ext).Pending(t.Context())

	require.NoError(t, err)
	byName := map[string]local.Entry{}
	for _, entry := range entries {
		byName[filepath.Base(entry.Path)] = entry
	}
	require.Len(t, byName, 5)
	pkg := byName[queuedPackageName]
	assert.Equal(t, local.QueuedPackage, pkg.Kind)
	assert.Equal(t, demoID, pkg.ID)
	assert.Equal(t, "1.0.0", pkg.Release.Version.String())
	assert.Equal(t, digest, pkg.Release.Digest)
	require.NoError(t, pkg.Invalid)
	request := byName[queuedRequestName]
	assert.Equal(t, local.QueuedUninstall, request.Kind)
	assert.Equal(t, demoID, request.ID)
	assert.Equal(t, "abc", request.Release.Digest)
	require.NoError(t, request.Invalid)
	require.Error(t, byName["broken.crowbar-ext"].Invalid)
	require.Error(t, byName["uninstall-bad.json"].Invalid)
	require.Error(t, byName["uninstall-id.json"].Invalid)
}

func TestIncomingPendingOfAnEmptyQueue(t *testing.T) {
	entries, err := extension.NewIncoming(newRig(t).ext).Pending(t.Context())

	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestIncomingSettlesQueuedFiles(t *testing.T) {
	r := newRig(t)
	incoming := extension.NewIncoming(r.ext)
	discarded := r.queue(t, "a.crowbar-ext", []byte("x"))
	quarantined := r.queue(t, "b.crowbar-ext", []byte("x"))

	require.NoError(t, incoming.Discard(discarded))
	require.NoError(t, incoming.Quarantine(quarantined))

	assert.NoFileExists(t, discarded)
	assert.NoFileExists(t, quarantined)
	assert.FileExists(t, filepath.Join(r.home, "incoming", "failed", "b.crowbar-ext"))
}

func TestIncomingChangesSignalsAQueuedFile(t *testing.T) {
	r := newRig(t)
	ctx := t.Context()
	changes := extension.NewIncoming(r.ext).Changes(ctx)

	r.queue(t, queuedPackageName, []byte("x"))

	select {
	case _, open := <-changes:
		assert.True(t, open)
	case <-time.After(changeDeadline):
		t.Fatal("no change signalled")
	}
}
