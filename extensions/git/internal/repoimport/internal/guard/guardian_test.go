package guard_test

import (
	"slices"
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
)

type protectedCase struct {
	name  string
	setup func(w *World)
	Keys  []string
}

func (c protectedCase) run(t *testing.T) {
	w := NewWorld()
	c.setup(w)
	w.Repo(t, "")
	if got := w.Keys(); !slices.Equal(got, c.Keys) {
		t.Fatalf("keys = %v, want %v", got, c.Keys)
	}
}

func TestProtectedWorktreeProvisioning(t *testing.T) {
	tests := []protectedCase{
		{
			name:  "a missing branch is skipped",
			setup: func(w *World) { w.Protected = []string{"develop"} },
			Keys:  []string{RepoKey},
		},
		{
			name:  "a local branch gets a worktree",
			setup: func(w *World) { w.Protected = []string{"develop"}; w.Local["develop"] = true },
			Keys:  []string{RepoKey, DevelopKey},
		},
		{
			name:  "a branch only on origin gets a worktree",
			setup: func(w *World) { w.Protected = []string{"develop"}; w.Tracking["develop"] = true },
			Keys:  []string{RepoKey, DevelopKey},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestProtectedWorktreeIsLockedAndOwnsAThread(t *testing.T) {
	w := NewWorld()
	w.Protected = []string{"develop"}
	w.Local["develop"] = true
	w.Repo(t, "")
	stored := w.Get(DevelopKey)
	spec := stored.Spec
	if spec.Style.Font != record.FontMono || spec.Style.TitleFrom != record.TitleFromLabel {
		t.Fatalf("style = %+v", spec.Style)
	}
	if spec.Style.Label != "develop" {
		t.Fatalf("style = %+v", spec.Style)
	}
	if *spec.Parent != RepoKey || *spec.Path != DevelopPath {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
	want := site.Folder{ID: stored.ID, Owner: DevelopKey, Kind: scope.KindWorktree}
	if len(w.Locks) != 1 || w.Locks[0] != want {
		t.Fatalf("locks = %v, want %v", w.Locks, want)
	}
	if !slices.Equal(w.Threads, []string{RepoKey, DevelopKey}) {
		t.Fatalf("threads = %v", w.Threads)
	}
	if !slices.Equal(w.CheckedOut, []string{DevelopPath}) {
		t.Fatalf("checked out = %v", w.CheckedOut)
	}
}

func TestProtectedWorktreeHintsStayFlat(t *testing.T) {
	w := NewWorld()
	w.Protected = []string{"release/1.0"}
	w.Local["release/1.0"] = true
	w.Repo(t, "")
	want := "/home/u/.crowbar/spaces/space-1/git/release-1.0.1"
	if !slices.Equal(w.CheckedOut, []string{want}) {
		t.Fatalf("checked out = %v", w.CheckedOut)
	}
}

func TestProtectedWorktreeFailureIsLoggedAndTheImportStands(t *testing.T) {
	w := NewWorld()
	w.Protected = []string{"develop"}
	w.Local["develop"] = true
	w.AddErr = w.Boom
	key, err := w.Adder().Add(locale.Request{Space: Space, Path: RepoPath})
	if err != nil || key != RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if len(w.Warnings) != 1 || !slices.Equal(w.Keys(), []string{RepoKey}) {
		t.Fatalf("warnings = %v keys = %v", w.Warnings, w.Keys())
	}
}

func TestProtectedWorktreesAreNotProvisionedTwice(t *testing.T) {
	w := NewWorld()
	w.Protected = []string{"develop", "main"}
	w.Local["develop"] = true
	w.Local["main"] = true
	parent := RepoKey
	path := DevelopPath
	top := RepoPath
	_, _ = w.Upsert(Space, record.Spec{Key: RepoKey, Path: &top}, 0)
	_, _ = w.Upsert(Space, record.Spec{
		Key:    DevelopKey,
		Parent: &parent,
		Path:   &path,
		Style:  record.Style{Label: "develop"},
	}, 0)
	_, _ = w.Upsert(Space, record.Spec{Key: RepoKey + "/branch:main"}, 0)
	w.Repo(t, "")
	if len(w.CheckedOut) != 0 || len(w.Locks) != 0 {
		t.Fatalf("provisioned again: %v %v", w.CheckedOut, w.Locks)
	}
}
