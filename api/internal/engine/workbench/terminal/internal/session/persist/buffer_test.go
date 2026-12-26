package persist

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
	buf *Buffer,
	wrap func(real *os.File) tempFile,
) {
	t.Helper()
	buf.createTemp = func(
		dir string,
		pattern string,
	) (
		tempFile,
		error,
	) {
		real, err := os.CreateTemp(dir, pattern)
		require.NoError(t, err)
		return wrap(real), nil
	}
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
	buf *Buffer,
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
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(append([]string{t.TempDir()}, tt.subdirs...)...)
			buf := NewBuffer(dir)

			require.NoError(t, buf.Write("sess", tt.data))

			got, err := buf.Read("sess")
			require.NoError(t, err)
			assert.Equal(t, tt.data, got)
			matches, err := filepath.Glob(filepath.Join(dir, "sess.buf-*"))
			require.NoError(t, err)
			assert.Empty(t, matches)
		})
	}
}

func TestBuffer_ReadMissingIsEmpty(t *testing.T) {
	got, err := NewBuffer(t.TempDir()).Read("absent")

	require.NoError(t, err)
	assert.Nil(t, got)
}

func removeExistingFile(
	t *testing.T,
	_ string,
	buf *Buffer,
) {
	t.Helper()
	require.NoError(t, buf.Write("s", []byte("data")))
}

func leaveMissing(
	_ *testing.T,
	_ string,
	_ *Buffer,
) {
}

func blockWithDirectory(
	t *testing.T,
	dir string,
	_ *Buffer,
) {
	t.Helper()
	occupy(t, filepath.Join(dir, "s.buf"))
}

func TestBuffer_Delete(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, dir string, buf *Buffer)
		wantErr string
	}{
		{name: "removes the file", prepare: removeExistingFile},
		{name: "missing file is not an error", prepare: leaveMissing},
		{name: "wraps an IO error", prepare: blockWithDirectory, wantErr: "delete s"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			buf := NewBuffer(dir)
			tt.prepare(t, dir, buf)

			assertDeleted(t, buf, buf.Delete("s"), tt.wantErr)
		})
	}
}

func assertDeleted(
	t *testing.T,
	buf *Buffer,
	err error,
	wantErr string,
) {
	t.Helper()
	if wantErr != "" {
		require.ErrorContains(t, err, wantErr)
		return
	}
	require.NoError(t, err)
	got, readErr := buf.Read("s")
	require.NoError(t, readErr)
	assert.Nil(t, got)
}

func TestBuffer_ConcurrentWritesLeaveOnePayload(t *testing.T) {
	buf := NewBuffer(t.TempDir())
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
		wrap func(real *os.File) tempFile
		want string
	}{
		{name: "write", wrap: func(r *os.File) tempFile { return &faultyFile{real: r, failWrite: true} }, want: "write temp"},
		{name: "sync", wrap: func(r *os.File) tempFile { return &faultyFile{real: r, failSync: true} }, want: "sync temp"},
		{name: "close", wrap: func(r *os.File) tempFile { return &faultyFile{real: r, failClose: true} }, want: "close temp"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			buf := NewBuffer(dir)
			injectFile(t, buf, tt.wrap)

			err := buf.Write("s", []byte("data"))

			require.ErrorContains(t, err, tt.want)
			entries, readErr := os.ReadDir(dir)
			require.NoError(t, readErr)
			assert.Empty(t, entries)
		})
	}
}

func TestBuffer_WriteCreateTempFailure(t *testing.T) {
	buf := NewBuffer(t.TempDir())
	buf.createTemp = func(
		string,
		string,
	) (
		tempFile,
		error,
	) {
		return nil, errInjected
	}

	err := buf.Write("s", []byte("data"))

	require.ErrorIs(t, err, errInjected)
	assert.ErrorContains(t, err, "create temp")
}

func TestBuffer_WriteMkdirFailure(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "iam-a-file")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))

	err := NewBuffer(filepath.Join(blocker, "child")).Write("s", []byte("data"))

	assert.ErrorContains(t, err, "mkdir")
}

func TestBuffer_WriteRenameFailureRemovesTemp(t *testing.T) {
	dir := t.TempDir()
	occupy(t, filepath.Join(dir, "s.buf"))

	err := NewBuffer(dir).Write("s", []byte("data"))

	require.ErrorContains(t, err, "rename")
	matches, globErr := filepath.Glob(filepath.Join(dir, "s.buf-*"))
	require.NoError(t, globErr)
	assert.Empty(t, matches)
}

func TestBuffer_WriteReportsCleanupFailureWithRenameFailure(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	t.Cleanup(func() { require.NoError(t, os.Chmod(dir, 0o700)) })
	buf := NewBuffer(dir)
	injectFile(t, buf, func(real *os.File) tempFile {
		return &faultyFile{real: real, afterClose: func() { require.NoError(t, os.Chmod(dir, 0o500)) }}
	})

	err := buf.Write("s", []byte("data"))

	require.ErrorIs(t, err, fs.ErrPermission)
	require.ErrorContains(t, err, "persistence: rename")
	assert.ErrorContains(t, err, "persistence: remove temp")
}
