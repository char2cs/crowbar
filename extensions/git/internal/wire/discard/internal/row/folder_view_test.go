package row_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type folderSource struct {
	folders  []domainspec.Folder
	upserted []domainspec.Spec
	revs     []uint64
	removed  []string
	err      error
}

func (s *folderSource) List(space string) (
	folders []domainspec.Folder,
	err error,
) {
	return s.folders, s.err
}

func (s *folderSource) Upsert(
	spec domainspec.Spec,
	expectedRev *uint64,
) (
	folder domainspec.Folder,
	err error,
) {
	s.upserted = append(s.upserted, spec)
	s.revs = append(s.revs, *expectedRev)
	return domainspec.Folder{Spec: spec}, s.err
}

func (s *folderSource) Remove(
	space string,
	key string,
) error {
	s.removed = append(s.removed, key)
	return s.err
}

type lockChecker map[string]bool

func (c lockChecker) Check(
	owner string,
	operation scope.Operation,
) error {
	if c[owner] {
		return veto.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}

type worktreeLister struct {
	entries map[string][]worktree.Entry
	err     error
	listed  []string
}

func (l *worktreeLister) List(repo string) (
	entries []worktree.Entry,
	err error,
) {
	l.listed = append(l.listed, repo)
	return l.entries[repo], l.err
}

type warnings []string

func (w *warnings) Warn(message string) {
	*w = append(*w, message)
}

func pointerTo(value string) *string {
	return &value
}

func folderSpec(
	key string,
	parent *string,
	path *string,
	label string,
	phase domainspec.Phase,
) domainspec.Folder {
	return domainspec.Folder{
		Rev: 4,
		Spec: domainspec.Spec{
			Key:    key,
			Parent: parent,
			Path:   path,
			Style:  style.Style{Label: label},
			State:  domainspec.State{Phase: phase},
		},
	}
}

func TestFoldersListReadsOwnerKindBranchLockAndBusy(t *testing.T) {
	const (
		repoKey   = "repo:/work/app"
		wtKey     = "repo:/work/app/wt:/alloc/feat"
		lockedKey = "repo:/work/app/wt:/alloc/main"
		holdKey   = "repo:/work/app/branch:release"
	)
	source := &folderSource{folders: []domainspec.Folder{
		folderSpec(repoKey, nil, pointerTo("/work/app"), "app", domainspec.PhaseReady),
		folderSpec(wtKey, pointerTo(repoKey), pointerTo("/alloc/feat"), "feat", domainspec.PhaseBusy),
		folderSpec(lockedKey, pointerTo(repoKey), pointerTo("/alloc/main"), "main", domainspec.PhaseReady),
		folderSpec(holdKey, pointerTo(repoKey), nil, "release", domainspec.PhaseReady),
		folderSpec("notes", pointerTo(repoKey), nil, "Notes", domainspec.PhaseReady),
	}}
	lister := &worktreeLister{entries: map[string][]worktree.Entry{"/work/app": {
		{Path: "/work/app", Branch: "main"},
		{Path: "/alloc/feat/", Branch: "feat"},
		{Path: "/alloc/main", Branch: "main"},
	}}}
	deps := wire.NewDeps(wire.Ports{
		Folders:   source,
		Locks:     lockChecker{lockedKey: true},
		Worktrees: lister,
		Logger:    &warnings{},
	})
	got, err := deps.Folders.List("space")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	want := []tree.Folder{
		{Key: repoKey, Label: "app", Kind: tree.KindRepo, Root: "/work/app", Path: "/work/app"},
		{Key: wtKey, Label: "feat", Parent: repoKey, Kind: tree.KindWorktree, Root: "/work/app", Path: "/alloc/feat", Branch: "feat", Busy: true},
		{Key: lockedKey, Label: "main", Parent: repoKey, Kind: tree.KindWorktree, Root: "/work/app", Path: "/alloc/main", Branch: "main", Locked: true},
		{Key: holdKey, Label: "release", Parent: repoKey, Kind: tree.KindPlaceholder, Root: "/work/app", Branch: "release"},
		{Key: "notes", Label: "Notes", Parent: repoKey, Kind: tree.KindUser},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("folders =\n%+v\nwant\n%+v", got, want)
	}
	if !reflect.DeepEqual(lister.listed, []string{"/work/app"}) {
		t.Fatalf("worktrees listed %v, want one listing per repository", lister.listed)
	}
}

func TestFoldersListKeepsGoingWhenWorktreesCannotBeListed(t *testing.T) {
	const wtKey = "repo:/gone/wt:/alloc/feat"
	source := &folderSource{folders: []domainspec.Folder{
		folderSpec(wtKey, nil, pointerTo("/alloc/feat"), "feat", domainspec.PhaseReady),
	}}
	logs := &warnings{}
	deps := wire.NewDeps(wire.Ports{
		Folders:   source,
		Locks:     lockChecker{},
		Worktrees: &worktreeLister{err: errBoom},
		Logger:    logs,
	})
	got, err := deps.Folders.List("space")
	if err != nil || len(got) != 1 {
		t.Fatalf("list = (%+v, %v), want one folder", got, err)
	}
	if got[0].Branch != "" {
		t.Fatalf("branch = %q, want none", got[0].Branch)
	}
	if len(*logs) != 1 {
		t.Fatalf("warnings = %v, want one", *logs)
	}
}

func TestFoldersListReturnsHostFailure(t *testing.T) {
	deps := wire.NewDeps(wire.Ports{Folders: &folderSource{err: errBoom}, Locks: lockChecker{}})
	if _, err := deps.Folders.List("space"); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want %v", err, errBoom)
	}
}

type reparentCase struct {
	name       string
	key        string
	parent     string
	wantParent *string
	wantErr    bool
}

func checkReparent(
	t *testing.T,
	tc reparentCase,
) {
	source := &folderSource{folders: []domainspec.Folder{
		folderSpec(reparentChild, pointerTo("repo:/old"), nil, "feat", domainspec.PhaseReady),
	}}
	deps := wire.NewDeps(wire.Ports{Folders: source})
	err := deps.Folders.Reparent("space", tc.key, tc.parent)
	if (err != nil) != tc.wantErr {
		t.Fatalf("reparent err = %v, want failure %v", err, tc.wantErr)
	}
	if tc.wantErr {
		return
	}
	if !reflect.DeepEqual(source.upserted[0].Parent, tc.wantParent) {
		t.Fatalf("parent = %v, want %v", source.upserted[0].Parent, tc.wantParent)
	}
	if source.revs[0] != 4 {
		t.Fatalf("expected revision = %d, want 4", source.revs[0])
	}
}

const (
	reparentParent = "repo:/work/app"
	reparentChild  = "repo:/work/app/wt:/alloc/feat"
)

func TestFoldersReparent(t *testing.T) {
	cases := []reparentCase{
		{"to a folder", reparentChild, reparentParent, pointerTo(reparentParent), false},
		{"to the top level", reparentChild, "", nil, false},
		{"unknown folder", "repo:/missing", reparentParent, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkReparent(t, tc) })
	}
}

func TestFoldersReparentReturnsHostFailure(t *testing.T) {
	deps := wire.NewDeps(wire.Ports{Folders: &folderSource{err: errBoom}})
	if err := deps.Folders.Reparent("space", "k", "p"); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want %v", err, errBoom)
	}
}

func TestFoldersRemove(t *testing.T) {
	source := &folderSource{}
	deps := wire.NewDeps(wire.Ports{Folders: source})
	if err := deps.Folders.Remove("space", "repo:/r/wt:/w"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if !reflect.DeepEqual(source.removed, []string{"repo:/r/wt:/w"}) {
		t.Fatalf("removed = %v", source.removed)
	}
}

var errBoom = errors.New("boom")
