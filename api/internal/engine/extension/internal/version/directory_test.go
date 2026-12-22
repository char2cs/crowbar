package version_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
)

func releaseOf(
	t *testing.T,
	versions version.Set,
	number string,
	files map[string][]byte,
) {
	t.Helper()
	_, err := versions.Extraction.Extract("demo", number, files)
	require.NoError(t, err)
	require.NoError(t, versions.Rotation.Activate("demo", number))
}

type testDirectoryCurrentCase struct {
	name     string
	releases []string
	want     string
	missing  bool
}

func TestDirectoryCurrent(t *testing.T) {
	tests := []testDirectoryCurrentCase{
		{name: "never installed", missing: true},
		{name: "one release", releases: []string{"1.0.0"}, want: "1.0.0"},
		{name: "the latest activated release", releases: []string{"1.0.0", "2.0.0"}, want: "2.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testDirectoryCurrentCase) run(
	t *testing.T,
) {
	versions := version.New(t.TempDir())
	for _, number := range tt.releases {
		releaseOf(t, versions, number, map[string][]byte{layout.ManifestName: []byte(number)})
	}

	got, err := versions.Catalog.Current("demo")

	if tt.missing {
		require.ErrorIs(t, err, fault.ErrNotFound)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tt.want, got)
}

type testDirectoryRollbackCase struct {
	name     string
	releases []string
	want     string
	wantErr  bool
}

func TestDirectoryRollback(t *testing.T) {
	tests := []testDirectoryRollbackCase{
		{name: "back to the previous release", releases: []string{"1.0.0", "2.0.0"}, want: "1.0.0"},
		{name: "nothing to go back to", releases: []string{"1.0.0"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testDirectoryRollbackCase) run(
	t *testing.T,
) {
	home := t.TempDir()
	versions := version.New(home)
	for _, number := range tt.releases {
		releaseOf(t, versions, number, map[string][]byte{layout.ManifestName: []byte(number)})
	}

	err := versions.Rotation.Rollback("demo")

	if tt.wantErr {
		require.ErrorIs(t, err, fault.ErrNotFound)
		return
	}
	require.NoError(t, err)
	current, err := versions.Catalog.Current("demo")
	require.NoError(t, err)
	assert.Equal(t, tt.want, current)
	assert.NoDirExists(t, versions.Extraction.VersionDir("demo", "2.0.0"))
}

func TestDirectorySettle(t *testing.T) {
	versions := version.New(t.TempDir())
	releaseOf(t, versions, "1.0.0", map[string][]byte{layout.ManifestName: []byte("1")})
	releaseOf(t, versions, "2.0.0", map[string][]byte{layout.ManifestName: []byte("2")})

	require.NoError(t, versions.Rotation.Settle("demo"))

	assert.NoDirExists(t, versions.Extraction.VersionDir("demo", "1.0.0"))
	assert.DirExists(t, versions.Extraction.VersionDir("demo", "2.0.0"))
	require.ErrorIs(t, versions.Rotation.Rollback("demo"), fault.ErrNotFound)
	require.ErrorIs(t, versions.Rotation.Settle("other"), fault.ErrNotFound)
}

type testDirectoryExtractCase struct {
	name  string
	files map[string][]byte
	want  map[string]string
}

func TestDirectoryExtract(t *testing.T) {
	tests := []testDirectoryExtractCase{
		{
			name:  "nested files",
			files: map[string][]byte{layout.ManifestName: []byte("m"), "ui/index.html": []byte("<html>")},
			want:  map[string]string{layout.ManifestName: "m", "ui/index.html": "<html>"},
		},
		{name: "no files", files: map[string][]byte{}, want: map[string]string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testDirectoryExtractCase) run(
	t *testing.T,
) {
	versions := version.New(t.TempDir())

	created, err := versions.Extraction.Extract("demo", "1.0.0", tt.files)

	require.NoError(t, err)
	assert.Equal(t, versions.Extraction.VersionDir("demo", "1.0.0"), created)
	for name, content := range tt.want {
		got, err := os.ReadFile(filepath.Join(created, filepath.FromSlash(name)))
		require.NoError(t, err)
		assert.Equal(t, content, string(got))
	}
}

func TestDirectoryExtractKeepsAReferencedRelease(t *testing.T) {
	versions := version.New(t.TempDir())
	releaseOf(t, versions, "1.0.0", map[string][]byte{layout.ManifestName: []byte("kept")})

	created, err := versions.Extraction.Extract("demo", "1.0.0", map[string][]byte{layout.ManifestName: []byte("new")})

	require.NoError(t, err)
	assert.Empty(t, created)
	got, err := versions.Reader.Manifest("demo")
	require.NoError(t, err)
	assert.Equal(t, "kept", string(got))
}

func TestDirectoryExtractReplacesAnUnreferencedLeftover(t *testing.T) {
	versions := version.New(t.TempDir())
	_, err := versions.Extraction.Extract("demo", "1.0.0", map[string][]byte{layout.ManifestName: []byte("old")})
	require.NoError(t, err)

	_, err = versions.Extraction.Extract("demo", "1.0.0", map[string][]byte{layout.ManifestName: []byte("new")})

	require.NoError(t, err)
	got, err := os.ReadFile(filepath.Join(versions.Extraction.VersionDir("demo", "1.0.0"), layout.ManifestName))
	require.NoError(t, err)
	assert.Equal(t, "new", string(got))
}

func TestDirectoryFile(t *testing.T) {
	versions := version.New(t.TempDir())
	releaseOf(t, versions, "1.0.0", map[string][]byte{layout.ManifestName: []byte("m"), "dir/a.txt": []byte("a")})
	tests := []struct {
		name    string
		file    string
		want    string
		wantErr error
	}{
		{name: "manifest", file: layout.ManifestName, want: "m"},
		{name: "nested file", file: "dir/a.txt", want: "a"},
		{name: "missing file", file: "nope", wantErr: fault.ErrNotFound},
		{name: "escaping path", file: "../x", wantErr: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := versions.Reader.File("demo", tt.file)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, string(got))
		})
	}
	_, err := versions.Reader.File("other", layout.ManifestName)
	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestDirectoryInstalled(t *testing.T) {
	home := t.TempDir()
	versions := version.New(home)
	releaseOf(t, versions, "1.0.0", map[string][]byte{layout.ManifestName: []byte("m")})
	require.NoError(t, os.MkdirAll(filepath.Join(home, "unactivated"), layout.DirMode))
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".hidden"), layout.DirMode))

	got, err := versions.Catalog.Installed()

	require.NoError(t, err)
	assert.Equal(t, []string{"demo"}, idsOf(got))
	empty, err := version.New(filepath.Join(home, "absent")).Catalog.Installed()
	require.NoError(t, err)
	assert.Empty(t, empty)
}

func TestDirectoryRemoveAndDiscard(t *testing.T) {
	versions := version.New(t.TempDir())
	releaseOf(t, versions, "1.0.0", map[string][]byte{layout.ManifestName: []byte("1")})
	_, err := versions.Extraction.Extract("demo", "2.0.0", map[string][]byte{layout.ManifestName: []byte("2")})
	require.NoError(t, err)

	require.NoError(t, versions.Removal.Discard("demo", "2.0.0"))
	require.NoError(t, versions.Removal.Discard("demo", "1.0.0"))

	assert.NoDirExists(t, versions.Extraction.VersionDir("demo", "2.0.0"))
	assert.DirExists(t, versions.Extraction.VersionDir("demo", "1.0.0"))
	require.NoError(t, versions.Removal.Remove("demo"))
	assert.NoDirExists(t, filepath.Dir(versions.Extraction.VersionDir("demo", "1.0.0")))
}

type testRebuildableExtractCase struct {
	name   string
	damage func(t *testing.T, dir string)
	kept   bool
}

func TestRebuildableExtract(t *testing.T) {
	tests := []testRebuildableExtractCase{
		{name: "intact", damage: func(*testing.T, string) {}, kept: true},
		{name: "truncated member", damage: func(t *testing.T, dir string) {
			t.Helper()
			require.NoError(t, os.Truncate(filepath.Join(dir, "ui", "index.html"), 0))
		}},
		{name: "deleted member", damage: func(t *testing.T, dir string) {
			t.Helper()
			require.NoError(t, os.Remove(filepath.Join(dir, layout.ManifestName)))
		}},
		{name: "added member", damage: func(t *testing.T, dir string) {
			t.Helper()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "extra"), []byte("x"), layout.FileMode))
		}},
		{name: "half written partial inside", damage: func(t *testing.T, dir string) {
			t.Helper()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, ".unpack-x"), layout.DirMode))
			require.NoError(t, os.WriteFile(filepath.Join(dir, ".unpack-x", "half"), []byte("h"), layout.FileMode))
		}},
		{name: "whole version gone", damage: func(t *testing.T, dir string) {
			t.Helper()
			require.NoError(t, os.RemoveAll(dir))
		}},
		{name: "a file where the version belongs", damage: func(t *testing.T, dir string) {
			t.Helper()
			require.NoError(t, os.RemoveAll(dir))
			require.NoError(t, os.WriteFile(dir, nil, layout.FileMode))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testRebuildableExtractCase) run(
	t *testing.T,
) {
	home := t.TempDir()
	versions := version.NewRebuildable(home)
	files := map[string][]byte{layout.ManifestName: []byte("m"), "ui/index.html": []byte("<html>")}
	releaseOf(t, versions, "1.0.0", files)
	dir := versions.Extraction.VersionDir("demo", "1.0.0")
	tt.damage(t, dir)
	before, _ := os.Stat(dir)

	created, err := versions.Extraction.Extract("demo", "1.0.0", files)

	require.NoError(t, err)
	assert.Empty(t, created)
	assert.Equal(t, files, contentsOf(t, dir))
	current, err := versions.Catalog.Current("demo")
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", current)
	siblings, err := os.ReadDir(filepath.Dir(dir))
	require.NoError(t, err)
	assert.Len(t, siblings, 2)
	if !tt.kept {
		return
	}
	after, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, os.SameFile(before, after))
}

func TestRebuildableExtractReportsWhatItCreated(t *testing.T) {
	versions := version.NewRebuildable(t.TempDir())

	created, err := versions.Extraction.Extract("demo", "1.0.0", map[string][]byte{layout.ManifestName: []byte("m")})

	require.NoError(t, err)
	assert.Equal(t, versions.Extraction.VersionDir("demo", "1.0.0"), created)
}

func contentsOf(
	t *testing.T,
	dir string,
) (
	files map[string][]byte,
) {
	t.Helper()
	files = map[string][]byte{}
	require.NoError(t, fs.WalkDir(os.DirFS(dir), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		files[name], err = os.ReadFile(filepath.Join(dir, name))
		return err
	}))
	return files
}

func TestDirectoryRecover(t *testing.T) {
	home := t.TempDir()
	versions := version.New(home)
	releaseOf(t, versions, "1.0.0", map[string][]byte{layout.ManifestName: []byte("1")})
	partial := filepath.Join(home, "demo", ".unpack-123")
	require.NoError(t, os.MkdirAll(partial, layout.DirMode))
	inFlight := filepath.Join(home, layout.IncomingDir, ".tmp-copy")
	require.NoError(t, os.MkdirAll(filepath.Dir(inFlight), layout.DirMode))
	require.NoError(t, os.WriteFile(inFlight, []byte("half"), layout.FileMode))

	require.NoError(t, versions.Removal.Recover())

	assert.FileExists(t, inFlight)

	assert.NoDirExists(t, partial)
	assert.DirExists(t, versions.Extraction.VersionDir("demo", "1.0.0"))
	require.NoError(t, version.New(filepath.Join(home, "absent")).Removal.Recover())
}

func TestUsableSegment(t *testing.T) {
	tests := []struct {
		name    string
		segment string
		want    bool
	}{
		{name: "plain", segment: "1.0.0", want: true},
		{name: "empty", segment: ""},
		{name: "hidden", segment: ".current"},
		{name: "slash", segment: "a/b"},
		{name: "backslash", segment: `a\b`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, version.UsableSegment(tt.segment))
		})
	}
}

func idsOf[T ~string](
	ids []T,
) (
	names []string,
) {
	for _, id := range ids {
		names = append(names, string(id))
	}
	return names
}
