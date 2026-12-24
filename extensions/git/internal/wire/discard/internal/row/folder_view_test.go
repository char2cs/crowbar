package row_test

import (
	"errors"
	"reflect"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
)

type folderSource struct {
	folders  []spec.Folder
	upserted []spec.Spec
	revs     []uint64
	removed  []string
	err      error
}

func (s *folderSource) List(space string) (
	folders []spec.Folder,
	err error,
) {
	return s.folders, s.err
}

func (s *folderSource) Upsert(
	item spec.Spec,
	expectedRev *uint64,
) (
	folder spec.Folder,
	err error,
) {
	s.upserted = append(s.upserted, item)
	s.revs = append(s.revs, *expectedRev)
	return spec.Folder{Spec: item}, s.err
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
	entries map[string][]checkout.Entry
	err     error
	listed  []string
}

func (l *worktreeLister) List(repo string) (
	entries []checkout.Entry,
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
	phase spec.Phase,
) spec.Folder {
	return spec.Folder{
		Rev: 4,
		Spec: spec.Spec{
			Key:    key,
			Parent: parent,
			Path:   path,
			Style:  style.Style{Label: label},
			State:  spec.State{Phase: phase},
		},
	}
}

func TestFoldersListReadsOwnerKindBranchLockAndBusy(t *testing.T) {
	const (
		repoKey   = "repo:/work/app"
		wtKey     = "repo:/work/app/wt:/alloc/feat"
		lockedKey = "repo:/work/app/wt:/alloc/main"
		holdKey   = "repo:/work/app/branch:release"
		ownKey    = "repo:/work/app/branch:docs"
	)
	source := &folderSource{folders: []spec.Folder{
		folderSpec(repoKey, nil, pointerTo("/work/app"), "app", spec.PhaseReady),
		folderSpec(wtKey, pointerTo(repoKey), pointerTo("/alloc/feat"), "feat", spec.PhaseBusy),
		folderSpec(lockedKey, pointerTo(repoKey), pointerTo("/alloc/main"), "main", spec.PhaseReady),
		folderSpec(holdKey, pointerTo(repoKey), nil, "release", spec.PhaseReady),
		folderSpec("notes", pointerTo(repoKey), nil, "Notes", spec.PhaseReady),
		folderSpec(ownKey, pointerTo(repoKey), pointerTo("/alloc/docs"), "docs", spec.PhaseReady),
	}}
	lister := &worktreeLister{entries: map[string][]checkout.Entry{"/work/app": {
		{Path: "/work/app", Branch: "main"},
		{Path: "/alloc/feat/", Branch: "feat"},
		{Path: "/alloc/main", Branch: "main"},
		{Path: "/alloc/docs", Branch: "docs"},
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
		{Key: ownKey, Label: "docs", Parent: repoKey, Kind: tree.KindWorktree, Root: "/work/app", Path: "/alloc/docs", Branch: "docs"},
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
	source := &folderSource{folders: []spec.Folder{
		folderSpec(wtKey, nil, pointerTo("/alloc/feat"), "feat", spec.PhaseReady),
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
	t.Helper()
	source := &folderSource{folders: []spec.Folder{
		folderSpec(reparentChild, pointerTo("repo:/old"), nil, "feat", spec.PhaseReady),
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
