package repo_test

import (
	"io/fs"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
)

type memoryFiles struct {
	files map[string]string
	dirs  map[string][]repo.Entry
}

func (m memoryFiles) ReadFile(path string) (
	[]byte,
	error,
) {
	content, found := m.files[path]
	if !found {
		return nil, fs.ErrNotExist
	}
	return []byte(content), nil
}

func (m memoryFiles) ReadDir(path string) (
	[]repo.Entry,
	error,
) {
	entries, found := m.dirs[path]
	if !found {
		return nil, fs.ErrNotExist
	}
	return entries, nil
}

func checkout() memoryFiles {
	return memoryFiles{
		files: map[string]string{
			"/r/.gitignore":         "# note\n*.log\n\nbuild/\n",
			"/r/pkg/.gitignore":     "!keep.log\n/local\n",
			"/r/.git/info/exclude":  "secret\n",
			"/r/build/.gitignore":   "never-read\n",
			"/r/vendor/.gitignore ": "",
		},
		dirs: map[string][]repo.Entry{
			"/r":       {{Name: ".gitignore"}, {Name: ".git", Dir: true}, {Name: "pkg", Dir: true}, {Name: "build", Dir: true}},
			"/r/pkg":   {{Name: ".gitignore"}, {Name: "file.go"}},
			"/r/build": {{Name: ".gitignore"}},
		},
	}
}

func TestCollectCheckoutAnchorsNestedPatternsAndSkipsIgnoredDirectories(t *testing.T) {
	got, err := repo.CollectCheckout(checkout(), "/r")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"*.log", "build/", "!/pkg/**/keep.log", "/pkg/local", "!/.git/", "!/.git/**"}
	if !slices.Equal(got, want) {
		t.Fatalf("CollectCheckout = %v, want %v", got, want)
	}
}

func TestCollectRepoReadsTheExcludeFileFirst(t *testing.T) {
	got, err := repo.CollectRepo(checkout(), "/r")
	if err != nil {
		t.Fatal(err)
	}
	failed := len(got) == 0 || got[0] != "secret" || !slices.Contains(got, "*.log")
	if failed {
		t.Fatalf("CollectRepo = %v", got)
	}
}

func TestCollectCheckoutFailsWhenTheRootCannotBeListed(t *testing.T) {
	if _, err := repo.CollectCheckout(memoryFiles{}, filepath.Join("/missing")); err == nil {
		t.Fatal("CollectCheckout succeeded")
	}
}
