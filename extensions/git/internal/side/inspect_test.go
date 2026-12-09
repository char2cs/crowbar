package side_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

type inspectCase struct {
	name        string
	setup       func(t *testing.T, repo *fake.Repo)
	path        string
	wantPresent bool
	wantErr     func(t *testing.T, err error)
}

func linkInside(
	t *testing.T,
	repo *fake.Repo,
) {
	t.Helper()
	if err := os.Symlink("a.txt", filepath.Join(repo.Dir(), "link.txt")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
}

func makeDirectory(
	_ *testing.T,
	repo *fake.Repo,
) {
	repo.Write("dir/inner.txt", "x\n")
}

func (tc inspectCase) runAll(t *testing.T) {
	eachKind(t, tc.run)
}

func (tc inspectCase) run(
	t *testing.T,
	kind workingKind,
) {
	t.Helper()
	repo := fake.NewRepo(t)
	if tc.setup != nil {
		tc.setup(t, repo)
	}
	runner := side.NewExecGit(repo)
	_, present, err := kind.build(runner, &side.DiskFiles{}).Read(repo.Dir(), tc.path)
	if tc.wantErr != nil {
		tc.wantErr(t, err)
		return
	}
	if err != nil || present != tc.wantPresent {
		t.Fatalf("present = %v, err = %v, want present %v", present, err, tc.wantPresent)
	}
}

func TestWorkingRefusesWhatIsNotARegularFile(t *testing.T) {
	cases := []inspectCase{
		{name: "regular file", path: "a.txt", wantPresent: true},
		{name: "missing file", path: "missing.txt"},
		{name: "symlink", setup: linkInside, path: "link.txt", wantErr: requireAs[side.NotRegularError]},
		{
			name:    "directory",
			setup:   makeDirectory,
			path:    "dir",
			wantErr: requireAs[side.NotRegularError],
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.runAll)
	}
}
