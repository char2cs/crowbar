package side_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/source"
)

const oversize = side.MaxBytes + 1

type workingKind struct {
	name    string
	granted bool
}

func (k workingKind) build(
	runner *side.ExecGit,
	files *side.DiskFiles,
) source.Working {
	if k.granted {
		return side.NewFileWorking(runner, files)
	}
	return side.NewGitWorking(runner)
}

func eachKind(
	t *testing.T,
	run func(t *testing.T, kind workingKind),
) {
	t.Helper()
	kinds := []workingKind{
		{name: "fs.read", granted: true},
		{name: "git diff --no-index"},
	}
	for _, kind := range kinds {
		t.Run(kind.name, func(t *testing.T) { run(t, kind) })
	}
}

func text(value string) *string {
	return &value
}

func same(
	got *string,
	want *string,
) bool {
	if got == nil || want == nil {
		return got == want
	}
	return *got == *want
}

func deref(value *string) string {
	if value == nil {
		return "<absent>"
	}
	return *value
}

func requireAs[E error](
	t *testing.T,
	err error,
) {
	t.Helper()
	var target E
	if !errors.As(err, &target) {
		t.Fatalf("error = %v, want %T", err, target)
	}
}

func headRef(*fake.Repo) string {
	return "HEAD"
}

func rangeRef(repo *fake.Repo) string {
	return repo.Git("rev-parse", "HEAD~1") + "..HEAD"
}

type readCase struct {
	name    string
	setup   func(repo *fake.Repo)
	ref     func(repo *fake.Repo) string
	path    string
	oldPath string
	wantOld *string
	wantNew *string
	wantErr func(t *testing.T, err error)
}

func (tc readCase) runAll(t *testing.T) {
	eachKind(t, tc.run)
}

func (tc readCase) run(
	t *testing.T,
	kind workingKind,
) {
	t.Helper()
	repo := fake.NewRepo(t)
	if tc.setup != nil {
		tc.setup(repo)
	}
	runner := side.NewExecGit(repo)
	reader := side.New(runner, kind.build(runner, &side.DiskFiles{}))
	got, err := reader.Read(repo.Dir(), tc.ref(repo), tc.path, tc.oldPath)
	if tc.wantErr != nil {
		tc.wantErr(t, err)
		return
	}
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !same(got.Old, tc.wantOld) || !same(got.New, tc.wantNew) {
		t.Fatalf("texts = %v / %v, want %v / %v", deref(got.Old), deref(got.New), deref(tc.wantOld), deref(tc.wantNew))
	}
}

func commitHuge(repo *fake.Repo) {
	repo.Write("huge.txt", strings.Repeat("x", oversize))
	repo.Git("add", "huge.txt")
	repo.Git("commit", "--quiet", "-m", "huge")
}

func TestReadTexts(t *testing.T) {
	cases := []readCase{
		{
			name:    "edited tracked file",
			setup:   func(repo *fake.Repo) { repo.Write("a.txt", "changed\n") },
			ref:     headRef,
			path:    "a.txt",
			wantOld: text("a\n"),
			wantNew: text("changed\n"),
		},
		{
			name:    "untracked file has no old side",
			setup:   func(repo *fake.Repo) { repo.Write("new.txt", "one\ntwo\n") },
			ref:     headRef,
			path:    "new.txt",
			wantNew: text("one\ntwo\n"),
		},
		{
			name:    "deleted file has no new side",
			setup:   func(repo *fake.Repo) { repo.Git("rm", "--quiet", "a.txt") },
			ref:     headRef,
			path:    "a.txt",
			wantOld: text("a\n"),
		},
		{
			name:    "file without a final newline",
			setup:   func(repo *fake.Repo) { repo.Write("a.txt", "no newline") },
			ref:     headRef,
			path:    "a.txt",
			wantOld: text("a\n"),
			wantNew: text("no newline"),
		},
		{
			name:    "empty file",
			setup:   func(repo *fake.Repo) { repo.Write("a.txt", "") },
			ref:     headRef,
			path:    "a.txt",
			wantOld: text("a\n"),
			wantNew: text(""),
		},
		{
			name:    "carriage returns are kept",
			setup:   func(repo *fake.Repo) { repo.Write("a.txt", "x\r\ny\r\n") },
			ref:     headRef,
			path:    "a.txt",
			wantOld: text("a\n"),
			wantNew: text("x\r\ny\r\n"),
		},
		{
			name:    "renamed file reads the old path for the old side",
			setup:   func(repo *fake.Repo) { repo.Git("mv", "a.txt", "b.txt") },
			ref:     headRef,
			path:    "b.txt",
			oldPath: "a.txt",
			wantOld: text("a\n"),
			wantNew: text("a\n"),
		},
		{
			name: "committed range reads both revisions",
			setup: func(repo *fake.Repo) {
				repo.Write("a.txt", "second\n")
				repo.Git("commit", "--quiet", "-am", "second")
				repo.Write("a.txt", "dirty\n")
			},
			ref:     rangeRef,
			path:    "a.txt",
			wantOld: text("a\n"),
			wantNew: text("second\n"),
		},
		{
			name:    "revision side over the limit",
			setup:   commitHuge,
			ref:     rangeRef,
			path:    "huge.txt",
			wantErr: requireAs[fault.TooLargeError],
		},
		{
			name:    "worktree side over the limit",
			setup:   func(repo *fake.Repo) { repo.Write("huge.txt", strings.Repeat("x", oversize)) },
			ref:     headRef,
			path:    "huge.txt",
			wantErr: requireAs[fault.TooLargeError],
		},
		{name: "empty path", ref: headRef, wantErr: requireAs[fault.InvalidError]},
		{name: "path leaves the repository", ref: headRef, path: "../outside", wantErr: requireAs[fault.InvalidError]},
		{name: "old path leaves the repository", ref: headRef, path: "a.txt", oldPath: "../x", wantErr: requireAs[fault.InvalidError]},
		{
			name:    "ref is required",
			ref:     func(*fake.Repo) string { return "" },
			path:    "a.txt",
			wantErr: requireAs[fault.InvalidError],
		},
		{
			name:    "ref cannot be an option",
			ref:     func(*fake.Repo) string { return "--output=x" },
			path:    "a.txt",
			wantErr: requireAs[fault.InvalidError],
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.runAll)
	}
}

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
		{name: "symlink", setup: linkInside, path: "link.txt", wantErr: requireAs[fault.NotRegularError]},
		{
			name:    "directory",
			setup:   makeDirectory,
			path:    "dir",
			wantErr: requireAs[fault.NotRegularError],
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.runAll)
	}
}
