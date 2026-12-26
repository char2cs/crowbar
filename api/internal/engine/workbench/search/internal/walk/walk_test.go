package walk_test

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search/internal/walk"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	fileContent    = "content"
	dirPermission  = 0o755
	filePermission = 0o600
	benchFileCount = 500
	benchPkgCount  = 10
)

type skipperFunc func(absPath string, entry fs.DirEntry) bool

func (fn skipperFunc) Skip(
	absPath string,
	entry fs.DirEntry,
) bool {
	return fn(absPath, entry)
}

func skipNothing() walk.Skipper {
	return skipperFunc(func(
		string,
		fs.DirEntry,
	) bool {
		return false
	})
}

func skipRelative(
	root string,
	rels ...string,
) walk.Skipper {
	return skipperFunc(func(
		absPath string,
		_ fs.DirEntry,
	) bool {
		return slices.ContainsFunc(rels, func(rel string) bool {
			return absPath == filepath.Join(root, rel)
		})
	})
}

func buildTree(
	t *testing.T,
	root string,
	files []string,
) {
	t.Helper()
	for _, rel := range files {
		abs := filepath.Join(root, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(abs), dirPermission))
		require.NoError(t, os.WriteFile(abs, []byte(fileContent), filePermission))
	}
}

func collectRelative(
	t *testing.T,
	root string,
	paths <-chan string,
) (rels []string) {
	t.Helper()
	for abs := range paths {
		rel, err := filepath.Rel(root, abs)
		require.NoError(t, err)
		rels = append(rels, rel)
	}
	slices.Sort(rels)
	return rels
}

func TestWalk_Paths(t *testing.T) {
	tests := []struct {
		name    string
		files   []string
		skipper func(root string) walk.Skipper
		include []string
		exclude []string
		want    []string
	}{
		{
			name:    "all files in nested directories",
			files:   []string{"a.go", "b.go", "sub/c.go"},
			skipper: func(string) walk.Skipper { return skipNothing() },
			want:    []string{"a.go", "b.go", "sub/c.go"},
		},
		{
			name:    "empty directory",
			files:   nil,
			skipper: func(string) walk.Skipper { return skipNothing() },
			want:    nil,
		},
		{
			name:    "skipped file is excluded",
			files:   []string{"a.go", "vendor/lib.go"},
			skipper: func(root string) walk.Skipper { return skipRelative(root, "vendor/lib.go") },
			want:    []string{"a.go"},
		},
		{
			name:    "skipped directory drops its contents",
			files:   []string{"a.go", "ignored_dir/b.go", "ignored_dir/c.go"},
			skipper: func(root string) walk.Skipper { return skipRelative(root, "ignored_dir") },
			want:    []string{"a.go"},
		},
		{
			name:    "include glob keeps matching files",
			files:   []string{"main.go", "main.ts", "lib.go"},
			skipper: func(string) walk.Skipper { return skipNothing() },
			include: []string{"*.go"},
			want:    []string{"lib.go", "main.go"},
		},
		{
			name:    "exclude glob drops matching files",
			files:   []string{"main.go", "main_test.go", "lib.go"},
			skipper: func(string) walk.Skipper { return skipNothing() },
			exclude: []string{"*_test.go"},
			want:    []string{"lib.go", "main.go"},
		},
		{
			name:    "include and exclude combine",
			files:   []string{"a.go", "b_test.go", "c.ts"},
			skipper: func(string) walk.Skipper { return skipNothing() },
			include: []string{"*.go"},
			exclude: []string{"*_test.go"},
			want:    []string{"a.go"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			buildTree(t, root, tc.files)

			paths, err := walk.Walk(context.Background(), root, tc.skipper(root), tc.include, tc.exclude)
			require.NoError(t, err)

			assert.Equal(t, tc.want, collectRelative(t, root, paths))
		})
	}
}

func TestWalk_RejectsMissingRoot(t *testing.T) {
	_, err := walk.Walk(context.Background(), "/nonexistent/path/does/not/exist", skipNothing(), nil, nil)

	require.Error(t, err)
}

func TestWalk_RejectsMalformedGlob(t *testing.T) {
	tests := []struct {
		name    string
		include []string
		exclude []string
	}{
		{name: "include", include: []string{"["}},
		{name: "exclude", exclude: []string{"["}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := walk.Walk(context.Background(), t.TempDir(), skipNothing(), tc.include, tc.exclude)

			assert.ErrorIs(t, err, walk.ErrBadGlob)
		})
	}
}

func TestWalk_CancelledContextClosesChannel(t *testing.T) {
	root := t.TempDir()
	files := make([]string, 50)
	for i := range files {
		files[i] = filepath.Join("sub", fmt.Sprintf("file%02d.go", i))
	}
	buildTree(t, root, files)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	paths, err := walk.Walk(ctx, root, skipNothing(), nil, nil)
	require.NoError(t, err)
	for range paths {
	}
}

func TestWalk_PermissionDeniedSubdirectoryIsSkipped(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	root := t.TempDir()
	buildTree(t, root, []string{"a.go", "sub/b.go"})
	require.NoError(t, os.Chmod(filepath.Join(root, "sub"), 0o000))
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "sub"), dirPermission) })

	paths, err := walk.Walk(context.Background(), root, skipNothing(), nil, nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"a.go"}, collectRelative(t, root, paths))
}

func BenchmarkWalk_500Files(b *testing.B) {
	dir := b.TempDir()
	for i := range benchFileCount {
		sub := filepath.Join(dir, fmt.Sprintf("pkg%d", i%benchPkgCount))
		if err := os.MkdirAll(sub, dirPermission); err != nil {
			b.Fatal(err)
		}
		p := filepath.Join(sub, fmt.Sprintf("file%d.go", i))
		if err := os.WriteFile(p, []byte("package main\n"), filePermission); err != nil {
			b.Fatal(err)
		}
	}

	b.ResetTimer()
	b.ReportAllocs()
	for range b.N {
		paths, err := walk.Walk(context.Background(), dir, skipNothing(), nil, nil)
		if err != nil {
			b.Fatal(err)
		}
		for range paths {
		}
	}
}
