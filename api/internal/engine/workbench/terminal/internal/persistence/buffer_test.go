package persistence_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persistence"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errInjected = errors.New("injected failure")

type faultyFile struct {
	real       *os.File
	failWrite  bool
	failSync   bool
	failClose  bool
	afterClose func()
}

func (f *faultyFile) Write(
	p []byte,
) (
	int,
	error,
) {
	if f.failWrite {
		return 0, errInjected
	}
	return f.real.Write(p)
}

func (f *faultyFile) Name() string { return f.real.Name() }

func (f *faultyFile) Sync() error {
	if f.failSync {
		return errInjected
	}
	return f.real.Sync()
}

func (f *faultyFile) Close() error {
	closeErr := f.real.Close()
	if f.afterClose != nil {
		f.afterClose()
	}
	if f.failClose {
		return errInjected
	}
	return closeErr
}

func injectFile(
	t *testing.T,
	buf *persistence.Buffer,
	wrap func(real *os.File) persistence.TempFile,
) {
	t.Helper()
	buf.SetTempCreator(func(
		dir string,
		pattern string,
	) (
		persistence.TempFile,
		error,
	) {
		real, err := os.CreateTemp(dir, pattern)
		require.NoError(t, err)
		return wrap(real), nil
	})
}

func occupy(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.Mkdir(path, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(path, "occupant"), []byte("x"), 0o600))
}

func writeRepeatedly(
	t *testing.T,
	buf *persistence.Buffer,
	payload []byte,
) {
	t.Helper()
	for range 20 {
		assert.NoError(t, buf.Write("sess", payload))
	}
}

func TestBuffer_WriteReadRoundTrip(t *testing.T) {
	tests := []struct {
		name    string
		subdirs []string
		data    []byte
	}{
		{name: "existing dir", data: []byte("hello terminal scrollback")},
		{name: "creates nested dir", subdirs: []string{"nested", "subdir"}, data: []byte("hi")},
	}
	for _, tt := range tests {
		dir := filepath.Join(append([]string{t.TempDir()}, tt.subdirs...)...)
		buf := persistence.New(dir)

		require.NoError(t, buf.Write("sess", tt.data), tt.name)

		got, err := buf.Read("sess")
		require.NoError(t, err, tt.name)
		assert.Equal(t, tt.data, got, tt.name)
		matches, err := filepath.Glob(filepath.Join(dir, "sess.buf-*"))
		require.NoError(t, err, tt.name)
		assert.Empty(t, matches, tt.name)
	}
}

func TestBuffer_ReadMissingIsEmpty(t *testing.T) {
	got, err := persistence.New(t.TempDir()).Read("absent")

	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestBuffer_DeleteRemovesFile(t *testing.T) {
	buf := persistence.New(t.TempDir())
	require.NoError(t, buf.Write("s", []byte("data")))

	require.NoError(t, buf.Delete("s"))

	got, err := buf.Read("s")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestBuffer_DeleteMissingFileIsNotAnError(t *testing.T) {
	require.NoError(t, persistence.New(t.TempDir()).Delete("absent"))
}

func TestBuffer_DeleteWrapsIOError(t *testing.T) {
	dir := t.TempDir()
	occupy(t, filepath.Join(dir, "s.buf"))

	err := persistence.New(dir).Delete("s")

	require.ErrorContains(t, err, "delete s")
}

func TestBuffer_ConcurrentWritesLeaveOnePayload(t *testing.T) {
	buf := persistence.New(t.TempDir())
	payloads := [][]byte{bytes.Repeat([]byte("A"), 1024), bytes.Repeat([]byte("B"), 1024)}

	var wg sync.WaitGroup
	for _, payload := range payloads {
		wg.Go(func() { writeRepeatedly(t, buf, payload) })
	}
	wg.Wait()

	got, err := buf.Read("sess")
	require.NoError(t, err)
	assert.Contains(t, payloads, got)
}

func TestBuffer_WriteFailuresLeaveNothingBehind(t *testing.T) {
	tests := []struct {
		name string
		wrap func(real *os.File) persistence.TempFile
		want string
	}{
		{name: "write", wrap: func(r *os.File) persistence.TempFile { return &faultyFile{real: r, failWrite: true} }, want: "write temp"},
		{name: "sync", wrap: func(r *os.File) persistence.TempFile { return &faultyFile{real: r, failSync: true} }, want: "sync temp"},
		{name: "close", wrap: func(r *os.File) persistence.TempFile { return &faultyFile{real: r, failClose: true} }, want: "close temp"},
	}
	for _, tt := range tests {
		dir := t.TempDir()
		buf := persistence.New(dir)
		injectFile(t, buf, tt.wrap)

		err := buf.Write("s", []byte("data"))

		require.ErrorContains(t, err, tt.want, tt.name)
		entries, readErr := os.ReadDir(dir)
		require.NoError(t, readErr, tt.name)
		assert.Empty(t, entries, tt.name)
	}
}

func TestBuffer_WriteCreateTempFailure(t *testing.T) {
	buf := persistence.New(t.TempDir())
	buf.SetTempCreator(func(
		string,
		string,
	) (
		persistence.TempFile,
		error,
	) {
		return nil, errInjected
	})

	err := buf.Write("s", []byte("data"))

	require.ErrorIs(t, err, errInjected)
	assert.ErrorContains(t, err, "create temp")
}

func TestBuffer_WriteMkdirFailure(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "iam-a-file")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))

	err := persistence.New(filepath.Join(blocker, "child")).Write("s", []byte("data"))

	assert.ErrorContains(t, err, "mkdir")
}

func TestBuffer_WriteRenameFailureRemovesTemp(t *testing.T) {
	dir := t.TempDir()
	occupy(t, filepath.Join(dir, "s.buf"))

	err := persistence.New(dir).Write("s", []byte("data"))

	require.ErrorContains(t, err, "rename")
	matches, globErr := filepath.Glob(filepath.Join(dir, "s.buf-*"))
	require.NoError(t, globErr)
	assert.Empty(t, matches)
}

func TestBuffer_WriteReportsCleanupFailureWithRenameFailure(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	t.Cleanup(func() { require.NoError(t, os.Chmod(dir, 0o700)) })
	buf := persistence.New(dir)
	injectFile(t, buf, func(real *os.File) persistence.TempFile {
		return &faultyFile{real: real, afterClose: func() { require.NoError(t, os.Chmod(dir, 0o500)) }}
	})

	err := buf.Write("s", []byte("data"))

	require.ErrorIs(t, err, fs.ErrPermission)
	require.ErrorContains(t, err, "persistence: rename")
	assert.ErrorContains(t, err, "persistence: remove temp")
}
