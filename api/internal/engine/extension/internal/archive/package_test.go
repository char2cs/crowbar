package archive_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
)

func fileOfSize(
	t *testing.T,
	size int64,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "package.zip")
	file, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, file.Truncate(size))
	require.NoError(t, file.Close())
	return path
}

type testRequireSizeCase struct {
	name    string
	size    int64
	wantErr bool
}

func TestRequireSize(t *testing.T) {
	tests := []testRequireSizeCase{
		{name: "within the limit", size: 1},
		{name: "at the limit", size: quota.MaxPackageBytes},
		{name: "over the limit", size: quota.MaxPackageBytes + 1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
	require.Error(t, archive.RequireSize(filepath.Join(t.TempDir(), "missing")))
}

func (tt testRequireSizeCase) run(
	t *testing.T,
) {
	err := archive.RequireSize(fileOfSize(t, tt.size))

	if tt.wantErr {
		require.ErrorIs(t, err, archive.ErrRejected)
		return
	}
	require.NoError(t, err)
}

func TestReadPackage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "package.zip")
	require.NoError(t, os.WriteFile(path, []byte("content"), 0o600))

	raw, digest, err := archive.ReadPackage(path)

	require.NoError(t, err)
	assert.Equal(t, []byte("content"), raw)
	assert.Equal(t, digestOf("content"), digest)

	_, _, err = archive.ReadPackage(fileOfSize(t, quota.MaxPackageBytes+1))
	require.ErrorIs(t, err, archive.ErrRejected)
	_, _, err = archive.ReadPackage(filepath.Join(t.TempDir(), "missing"))
	require.Error(t, err)
}

func TestReadPackage_AFolderIsRefusedInPlainWords(t *testing.T) {
	folder := t.TempDir()

	_, _, err := archive.ReadPackage(folder)

	var rejected archive.Rejected
	require.ErrorAs(t, err, &rejected)
	assert.Equal(t, folder+" is a folder, not a package file", rejected.Reason)
}

type testCopyLimitedCase struct {
	name    string
	size    int64
	wantErr bool
}

func TestCopyLimited(t *testing.T) {
	tests := []testCopyLimitedCase{
		{name: "small", size: 4},
		{name: "over the limit", size: quota.MaxPackageBytes + 1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
	dst, err := os.Create(filepath.Join(t.TempDir(), "copy"))
	require.NoError(t, err)
	require.Error(t, archive.CopyLimited(dst, filepath.Join(t.TempDir(), "missing")))
}

func (tt testCopyLimitedCase) run(
	t *testing.T,
) {
	source := fileOfSize(t, tt.size)
	target := filepath.Join(t.TempDir(), "copy")
	dst, err := os.Create(target)
	require.NoError(t, err)

	err = archive.CopyLimited(dst, source)

	if tt.wantErr {
		require.ErrorIs(t, err, archive.ErrRejected)
		return
	}
	require.NoError(t, err)
	info, err := os.Stat(target)
	require.NoError(t, err)
	assert.Equal(t, tt.size, info.Size())
}
