package scope_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	filescope "github.com/char2cs/crowbar/extensions/git/internal/tool/filescope"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/tool"
)

var errDown = errors.New("down")

type checkoutCase struct {
	name    string
	owner   string
	wantDir string
	invalid bool
}

func (tc checkoutCase) run(t *testing.T) {
	source, refs := &scriptedDiff{}, &fixedRefs{}
	scope, err := wire.NewDeps(wire.Ports{Diff: source, Refs: refs, Folders: placedBranch()}).Scopes.Scope(spaceID, tc.owner, 0, 9)
	if tc.invalid {
		if problem.AsError(err).Kind != problem.KindInvalid {
			t.Fatalf("err = %v, want invalid", err)
		}
		return
	}
	if err != nil {
		t.Fatalf("scope: %v", err)
	}
	if scope.Base != baseCommit {
		t.Fatalf("base = %q", scope.Base)
	}
	if source.dirs[0] != tc.wantDir {
		t.Fatalf("diff dir = %q, want %q", source.dirs[0], tc.wantDir)
	}
	want := invocation.Call{FolderKey: tc.owner, OwnedFolder: tc.owner, CWD: tc.wantDir}
	if !reflect.DeepEqual(refs.calls[0], want) {
		t.Fatalf("base asked with %+v, want %+v", refs.calls[0], want)
	}
}

func TestScopeResolvesTheCheckoutOfTheOwner(t *testing.T) {
	cases := []checkoutCase{
		{name: "worktree", owner: "repo:/work/app/wt:/work/wt/feat", wantDir: "/work/wt/feat"},
		{name: "repo", owner: "repo:/work/app", wantDir: "/work/app"},
		{name: "a branch row with a path", owner: "repo:/work/app/branch:feat", wantDir: "/work/wt/placed"},
		{name: "a branch row without one", owner: "repo:/work/app/branch:held", invalid: true},
		{name: "not a git owner", owner: "folder-1", invalid: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func changedFile() scan.ChangedFile {
	return scan.ChangedFile{
		Path: "b.go", OldPath: "a.go", Status: "renamed", Additions: 2, Deletions: 3, IsPartial: true,
		Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 2, NewStart: 3, NewLines: 4}},
	}
}

func fileOutline() filescope.FileOutline {
	return filescope.FileOutline{
		Path: "b.go", OldPath: "a.go", IsPartial: true,
		Hunks: []filescope.Hunk{{OldStart: 1, OldLines: 2, NewStart: 3, NewLines: 4}},
	}
}

func TestScopeMapsFilesAndOutline(t *testing.T) {
	source := &scriptedDiff{file: changedFile(), total: 7}
	scope, err := wire.NewDeps(wire.Ports{Diff: source, Refs: &fixedRefs{}, Folders: fixedFolders{}}).Scopes.Scope(spaceID, worktreeOwner, 3, 1)
	want := filescope.Scope{
		Base:    baseCommit,
		Files:   []filescope.ScopeFile{{Path: "b.go", OldPath: "a.go", Status: "renamed", Additions: 2, Deletions: 3}},
		Outline: []filescope.FileOutline{fileOutline()},
		Total:   7,
	}
	if err != nil {
		t.Fatalf("scope: %v", err)
	}
	if !reflect.DeepEqual(scope, want) || source.window != [2]int{3, 1} {
		t.Fatalf("scope = %+v of %v, want %+v", scope, source.window, want)
	}
}

type outlineCase struct {
	name  string
	path  string
	file  scan.ChangedFile
	found bool
}

func (tc outlineCase) run(t *testing.T) {
	source := &scriptedDiff{file: tc.file}
	scopes := wire.NewDeps(wire.Ports{Diff: source, Refs: &fixedRefs{}, Folders: fixedFolders{}}).Scopes
	file, found, err := scopes.Outline(spaceID, worktreeOwner, tc.path)
	if err != nil || found != tc.found {
		t.Fatalf("found = %v, %v", found, err)
	}
	if found && !reflect.DeepEqual(file, fileOutline()) {
		t.Fatalf("file = %+v", file)
	}
}

func TestOutlineIsForAFileTheReviewCovers(t *testing.T) {
	cases := []outlineCase{
		{name: "a changed file", path: "b.go", file: changedFile(), found: true},
		{name: "an unchanged file", path: "z.go", file: changedFile()},
		{name: "a file git does not track yet", path: "n.go", file: scan.ChangedFile{Path: "n.go", Status: scan.StatusUntracked}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type failureCase struct {
	name string
	deps wire.Ports
	want string
}

func (tc failureCase) run(t *testing.T) {
	scopes := wire.NewDeps(tc.deps).Scopes
	_, scopeErr := scopes.Scope(spaceID, worktreeOwner, 0, 1)
	_, _, outlineErr := scopes.Outline(spaceID, worktreeOwner, "b.go")
	for _, err := range []error{scopeErr, outlineErr} {
		if !errors.Is(err, errDown) || !strings.HasPrefix(err.Error(), tc.want) {
			t.Fatalf("err = %v, want %q and the cause", err, tc.want)
		}
	}
}

func TestScopeWrapsEachFailure(t *testing.T) {
	cases := []failureCase{
		{"folders", wire.Ports{Diff: &scriptedDiff{}, Refs: &fixedRefs{}, Folders: fixedFolders{err: errDown}}, "review scope: folders"},
		{"base", wire.Ports{Diff: &scriptedDiff{}, Refs: &fixedRefs{err: errDown}, Folders: fixedFolders{}}, "review scope: base"},
		{"diff", wire.Ports{Diff: &scriptedDiff{err: errDown}, Refs: &fixedRefs{}, Folders: fixedFolders{}}, "review scope: files"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type fixedFolders struct {
	listed []spec.Folder
	err    error
}

func (f fixedFolders) List(string) (
	folders []spec.Folder,
	err error,
) {
	return f.listed, f.err
}

func placedBranch() fixedFolders {
	path := "/work/wt/placed"
	return fixedFolders{listed: []spec.Folder{
		{Spec: spec.Spec{Key: "repo:/work/app/branch:feat", Path: &path}},
		{Spec: spec.Spec{Key: "repo:/work/app/branch:held"}},
	}}
}

type scriptedDiff struct {
	file   scan.ChangedFile
	total  int
	err    error
	dirs   []string
	window [2]int
}

func (d *scriptedDiff) Window(
	dir string,
	_ string,
	offset int,
	limit int,
) (
	files []scan.ChangedFile,
	total int,
	err error,
) {
	d.dirs, d.window = append(d.dirs, dir), [2]int{offset, limit}
	return []scan.ChangedFile{d.file}, d.total, d.err
}

func (d *scriptedDiff) File(
	_ string,
	_ string,
	path string,
) (
	file scan.ChangedFile,
	found bool,
	err error,
) {
	return d.file, d.file.Path == path, d.err
}

type fixedRefs struct {
	err   error
	calls []invocation.Call
}

func (f *fixedRefs) Base(call invocation.Call) (
	ref string,
	err error,
) {
	f.calls = append(f.calls, call)
	return baseCommit, f.err
}

const (
	baseCommit = "abc123"
	spaceID    = "space"
)

const worktreeOwner = "repo:/work/app/wt:/work/wt/feat"
