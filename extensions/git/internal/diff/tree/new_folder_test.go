package tree_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/tree"
)

type folderGit struct {
	status string
	files  statusGit
}

func (g folderGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if args[0] == "status" {
		return cli.Result{Stdout: g.status}, nil
	}
	return g.files.Run(dir, args...)
}

type newFolderCase struct {
	name   string
	status string
	files  string
	want   []string
}

func (tc newFolderCase) run(t *testing.T) {
	git := folderGit{status: tc.status, files: statusGit{result: cli.Result{Stdout: tc.files}}}
	got, err := tree.ReadWorkingTree(git, "/r")
	if err != nil {
		t.Fatal(err)
	}
	dirty := got.Dirty()
	if len(dirty) != len(tc.want) {
		t.Fatalf("Dirty = %v, want %v", dirty, tc.want)
	}
	for _, path := range tc.want {
		if _, found := dirty[path]; !found {
			t.Fatalf("Dirty lacks %q: %v", path, dirty)
		}
	}
}

func TestANewFolderIsReadAsItsFiles(t *testing.T) {
	cases := []newFolderCase{
		{name: "its own files only", status: "? dir/\x00? dirty.txt\x00", files: "dir/a\x00dir/b/c\x00dirty.txt\x00", want: []string{"dir/a", "dir/b/c", "dirty.txt"}},
		{name: "a folder without listed files", status: "? nested/\x00", want: []string{"nested/"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestANewFolderThatCannotBeListedFailsTheRead(t *testing.T) {
	failures := []statusGit{
		{err: errors.New("spawn")},
		{result: cli.Result{ExitCode: 128, Stderr: "fatal"}},
	}
	if slices.ContainsFunc(failures, func(files statusGit) bool {
		_, err := tree.ReadWorkingTree(folderGit{status: "? dir/\x00", files: files}, "/r")
		return err == nil
	}) {
		t.Fatal("ReadWorkingTree succeeded")
	}
}
