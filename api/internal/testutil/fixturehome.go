package testutil

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	homeDirMode  = 0o700
	homeFileMode = 0o600
)

func FixtureHome(tb testing.TB) home.Home {
	tb.Helper()
	root := filepath.Join(tb.TempDir(), "home")
	if err := os.MkdirAll(root, homeDirMode); err != nil {
		tb.Fatalf("fixture home: create %s: %v", root, err)
	}
	h, err := home.At(root)
	if err != nil {
		tb.Fatalf("fixture home: %v", err)
	}
	return h
}

func WriteFile(
	tb testing.TB,
	h home.Home,
	rel string,
	content string,
) {
	tb.Helper()
	if !filepath.IsLocal(rel) {
		tb.Fatalf("write %q: path must stay inside the home", rel)
	}
	path := filepath.Join(h.Root(), rel)
	if err := os.MkdirAll(filepath.Dir(path), homeDirMode); err != nil {
		tb.Fatalf("write %s: create parents: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), homeFileMode); err != nil {
		tb.Fatalf("write %s: %v", rel, err)
	}
}

func TreeSnapshot(
	tb testing.TB,
	h home.Home,
) (snapshot []string) {
	tb.Helper()
	snapshot = []string{}
	err := filepath.WalkDir(h.Root(), snapshotWalker(h.Root(), &snapshot))
	if err != nil {
		tb.Fatalf("snapshot %s: %v", h.Root(), err)
	}
	sort.Strings(snapshot)
	return snapshot
}

func snapshotWalker(
	root string,
	snapshot *[]string,
) fs.WalkDirFunc {
	return func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		*snapshot = append(*snapshot, filepath.ToSlash(rel)+" "+strconv.FormatInt(info.Size(), 10))
		return nil
	}
}
