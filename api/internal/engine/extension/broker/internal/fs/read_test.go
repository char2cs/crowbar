package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

func writeSpaceFile(
	t *testing.T,
	fx fixture,
	name string,
	content string,
) string {
	t.Helper()
	path := filepath.Join(fx.space, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestRead(t *testing.T) {
	tests := []struct {
		name    string
		content string
		offset  int64
		length  int64
		want    string
	}{
		{name: "whole file", content: "hello world", length: 100, want: "hello world"},
		{name: "part", content: "hello world", offset: 6, length: 5, want: "world"},
		{name: "past end", content: "hello", offset: 10, length: 5, want: ""},
		{name: "exactly the limit", content: "x", length: brokermodel.MaxReadLength, want: "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t)
			path := writeSpaceFile(t, fx, "file.txt", tt.content)
			got, err := fx.files.Read(fx.scope, path, tt.offset, tt.length)
			require.NoError(t, err)
			require.Equal(t, tt.want, string(got))
		})
	}
}

func TestReadRefusals(t *testing.T) {
	tests := []struct {
		name    string
		offset  int64
		length  int64
		wantErr error
	}{
		{name: "negative offset", offset: -1, length: 1, wantErr: rejection.ErrInvalidRange},
		{name: "negative length", length: -1, wantErr: rejection.ErrInvalidRange},
		{name: "too long", length: brokermodel.MaxReadLength + 1, wantErr: rejection.ErrReadTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t)
			path := writeSpaceFile(t, fx, "file.txt", "x")
			_, err := fx.files.Read(fx.scope, path, tt.offset, tt.length)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestReadMissing(t *testing.T) {
	fx := newFixture(t)
	_, err := fx.files.Read(fx.scope, filepath.Join(fx.space, "absent"), 0, 1)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestReadDoesNotFollowSymlinksOutOfTheRoot(t *testing.T) {
	fx := newFixture(t)
	secretDir := filepath.Join(fx.home, ".ssh")
	require.NoError(t, os.MkdirAll(secretDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(secretDir, "id"), []byte("secret"), 0o600))
	require.NoError(t, os.Symlink(filepath.Join(secretDir, "id"), filepath.Join(fx.space, "file-link")))
	require.NoError(t, os.Symlink(secretDir, filepath.Join(fx.space, "dir-link")))
	tests := []struct {
		name string
		path string
	}{
		{name: "link to a file", path: filepath.Join(fx.space, "file-link")},
		{name: "file through a linked directory", path: filepath.Join(fx.space, "dir-link", "id")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fx.files.Read(fx.scope, tt.path, 0, 100)
			require.Error(t, err)
			require.Empty(t, got)
		})
	}
}

func TestReadFollowsSymlinksInsideTheRoot(t *testing.T) {
	fx := newFixture(t)
	writeSpaceFile(t, fx, "real", "data")
	require.NoError(t, os.Symlink("real", filepath.Join(fx.space, "alias")))
	got, err := fx.files.Read(fx.scope, filepath.Join(fx.space, "alias"), 0, 10)
	require.NoError(t, err)
	require.Equal(t, "data", string(got))
}
