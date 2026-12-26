package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/argument"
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
		{name: "exactly the limit", content: "x", length: tree.MaxReadLength, want: "x"},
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
		{name: "negative offset", offset: -1, length: 1, wantErr: argument.ErrInvalidRange},
		{name: "negative length", length: -1, wantErr: argument.ErrInvalidRange},
		{name: "too long", length: tree.MaxReadLength + 1, wantErr: argument.ErrReadTooLarge},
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

func TestList(t *testing.T) {
	fx := newFixture(t)
	require.NoError(t, os.WriteFile(filepath.Join(fx.space, "b.txt"), []byte("12345"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(fx.space, "a"), 0o755))
	require.NoError(t, os.Symlink("b.txt", filepath.Join(fx.space, "c")))
	entries, err := fx.files.List(fx.scope, fx.space)
	require.NoError(t, err)
	require.Len(t, entries, 3)
	require.Equal(t, "a", entries[0].Name)
	require.Equal(t, tree.KindDir, entries[0].Kind)
	require.Equal(t, "b.txt", entries[1].Name)
	require.Equal(t, tree.KindFile, entries[1].Kind)
	require.Equal(t, int64(5), entries[1].Size)
	require.Equal(t, "c", entries[2].Name)
	require.Equal(t, tree.KindSymlink, entries[2].Kind)
}

func TestListRefusals(t *testing.T) {
	fx := newFixture(t)
	require.NoError(t, os.WriteFile(filepath.Join(fx.space, "file"), nil, 0o644))
	require.NoError(t, os.Symlink(fx.home, filepath.Join(fx.space, "out")))
	tests := []struct {
		name string
		path string
	}{
		{name: "a file", path: filepath.Join(fx.space, "file")},
		{name: "missing", path: filepath.Join(fx.space, "absent")},
		{name: "link out of the root", path: filepath.Join(fx.space, "out")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := fx.files.List(fx.scope, tt.path)
			require.Error(t, err)
		})
	}
}

func TestStat(t *testing.T) {
	fx := newFixture(t)
	writeSpaceFile(t, fx, "file", "abc")
	require.NoError(t, os.Mkdir(filepath.Join(fx.space, "dir"), 0o755))
	require.NoError(t, os.Symlink(fx.home, filepath.Join(fx.space, "link")))
	tests := []struct {
		name     string
		wantKind tree.Kind
	}{
		{name: "file", wantKind: tree.KindFile},
		{name: "dir", wantKind: tree.KindDir},
		{name: "link", wantKind: tree.KindSymlink},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fx.files.Stat(fx.scope, filepath.Join(fx.space, tt.name))
			require.NoError(t, err)
			require.Equal(t, tt.name, got.Name)
			require.Equal(t, tt.wantKind, got.Kind)
			require.False(t, got.ModTime.IsZero())
		})
	}
}

func TestStatSize(t *testing.T) {
	fx := newFixture(t)
	path := writeSpaceFile(t, fx, "file", "abc")
	got, err := fx.files.Stat(fx.scope, path)
	require.NoError(t, err)
	require.Equal(t, int64(3), got.Size)
}

func TestStatMissing(t *testing.T) {
	fx := newFixture(t)
	_, err := fx.files.Stat(fx.scope, filepath.Join(fx.space, "absent"))
	require.ErrorIs(t, err, os.ErrNotExist)
}

type allocatedCase struct {
	name    string
	folder  func(base string) string
	wantDir bool
}

func (tc allocatedCase) run(t *testing.T) {
	fx := newFixture(t)
	base := filepath.Dir(fx.space)
	for _, dir := range []string{"crowbar/git/mine", "crowbar/git/swapped-out", "elsewhere/theirs"} {
		require.NoError(t, os.MkdirAll(filepath.Join(base, dir), 0o755))
	}
	require.NoError(t, os.Symlink(filepath.Join(base, "crowbar"), filepath.Join(base, "linked-home")))
	require.NoError(t, os.Symlink(filepath.Join(base, "elsewhere/theirs"), filepath.Join(base, "crowbar/git/replaced")))
	folder := tc.folder(base)
	scope := tree.Scope{Space: fx.space, Allocated: []string{folder}}

	entry, err := fx.files.Stat(scope, folder)

	require.NoError(t, err)
	assert.Equal(t, tc.wantDir, entry.Kind == tree.KindDir)
	_, err = fx.files.List(scope, filepath.Dir(folder))
	require.ErrorIs(t, err, rejection.ErrPathOutsideRoots)
}

func TestStatOfAnAllocatedFolderSaysWhenALinkStandsThere(t *testing.T) {
	cases := []allocatedCase{
		{name: "ordinary", folder: func(base string) string { return filepath.Join(base, "crowbar/git/mine") }, wantDir: true},
		{name: "home reached through a link", folder: func(base string) string { return filepath.Join(base, "linked-home/git/mine") }, wantDir: true},
		{name: "replaced by a link to another", folder: func(base string) string { return filepath.Join(base, "crowbar/git/replaced") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
