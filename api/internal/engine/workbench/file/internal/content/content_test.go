package content_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/content"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const oversizeBytes = 25<<20 + 1

func TestRead_EncodesTextAndBinary(t *testing.T) {
	invalidUTF8 := append(bytes.Repeat([]byte("x"), 8192), 0xE9)
	lateNUL := bytes.Repeat([]byte("x"), 8193)
	lateNUL[8192] = 0x00
	cases := []struct {
		name         string
		data         []byte
		wantEncoding string
	}{
		{name: "text", data: []byte("hello world"), wantEncoding: ""},
		{name: "large text stays text", data: bytes.Repeat([]byte("x"), 20000), wantEncoding: ""},
		{name: "binary bytes", data: []byte{0x00, 0x01, 0x02, 0x03, 0xFF}, wantEncoding: "base64"},
		{name: "NUL past the first window is binary", data: lateNUL, wantEncoding: "base64"},
		{name: "invalid UTF-8 is binary", data: invalidUTF8, wantEncoding: "base64"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertReadEncodes(t, tc.data, tc.wantEncoding)
		})
	}
}

func assertReadEncodes(
	t *testing.T,
	data []byte,
	wantEncoding string,
) {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "f"), data, 0o600))

	fc, err := content.Read(dir, "f")
	require.NoError(t, err)
	assert.Equal(t, wantEncoding, fc.Encoding)
	if wantEncoding == "" {
		assert.Equal(t, string(data), fc.Content)
		return
	}
	decoded, err := base64.StdEncoding.DecodeString(fc.Content)
	require.NoError(t, err)
	assert.Equal(t, data, decoded, "base64 round-trip must be byte-identical")
}

func TestRead_FailsForMissingOrDirectoryPaths(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o755))
	cases := []struct {
		name string
		rel  string
	}{
		{name: "missing file", rel: "missing.txt"},
		{name: "directory", rel: "sub"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := content.Read(dir, tc.rel)
			require.Error(t, err)
		})
	}
}

func TestRead_PermissionDenied(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "secret.txt")
	require.NoError(t, os.WriteFile(path, []byte("hello"), 0o600))
	require.NoError(t, os.Chmod(path, 0o000))
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })

	_, err := content.Read(dir, "secret.txt")
	require.Error(t, err)
}

func TestRead_RejectsOversizeFile(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "big.bin"), nil, 0o600))
	require.NoError(t, os.Truncate(filepath.Join(dir, "big.bin"), oversizeBytes))

	_, err := content.Read(dir, "big.bin")
	require.ErrorIs(t, err, safepath.ErrFileTooLarge)
}

func TestRead_RejectsFileThatGrowsPastCapAfterStat(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "growing")
	require.NoError(t, syscall.Mkfifo(fifo, 0o600))
	writerDone := make(chan error, 1)
	go func() {
		w, err := os.OpenFile(fifo, os.O_WRONLY, 0)
		if err != nil {
			writerDone <- err
			return
		}
		_, err = w.Write(make([]byte, oversizeBytes))
		writerDone <- errors.Join(err, w.Close())
	}()

	_, err := content.Read(dir, "growing")
	require.ErrorIs(t, err, safepath.ErrFileTooLarge)
	require.NoError(t, <-writerDone)
}

func TestRead_RejectsPathEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outside, "passwd"), []byte("root:x:0:0"), 0o600))
	cases := []struct {
		name string
		path string
	}{
		{name: "parent traversal", path: "../../etc/passwd"},
		{name: "absolute path", path: "/etc/passwd"},
		{name: "mid-path escape", path: "a/../../b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := content.Read(root, tc.path)
			require.ErrorIs(t, err, safepath.ErrPathEscapesWorkspace)
		})
	}
}

func TestReadAbs_RejectsRelativeAndUncleanPaths(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{name: "relative", path: "notes.md"},
		{name: "dot-dot", path: "/tmp/a/../notes.md"},
		{name: "double slash", path: "/tmp//notes.md"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := content.ReadAbs(tc.path)
			require.ErrorIs(t, err, safepath.ErrNotAbsolute)
		})
	}
}

func TestReadAbs_RejectsOversizeFile(t *testing.T) {
	abs := filepath.Join(t.TempDir(), "a.bin")
	require.NoError(t, os.WriteFile(abs, nil, 0o600))
	require.NoError(t, os.Truncate(abs, oversizeBytes))

	_, err := content.ReadAbs(abs)
	require.ErrorIs(t, err, safepath.ErrFileTooLarge)
}
