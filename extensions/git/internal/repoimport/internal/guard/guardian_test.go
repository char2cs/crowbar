package guard_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/importworld"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
)

type protectedCase struct {
	name  string
	setup func(w *importworld.World)
	Keys  []string
}

func (c protectedCase) run(t *testing.T) {
	w := importworld.NewWorld()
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
			setup: func(w *importworld.World) { w.Protected = []string{"develop"} },
			Keys:  []string{importworld.RepoKey},
		},
		{
			name:  "a local branch gets a worktree",
			setup: func(w *importworld.World) { w.Protected = []string{"develop"}; w.Local["develop"] = true },
			Keys:  []string{importworld.RepoKey, importworld.DevelopKey},
		},
		{
			name:  "a branch only on origin gets a worktree",
			setup: func(w *importworld.World) { w.Protected = []string{"develop"}; w.Tracking["develop"] = true },
			Keys:  []string{importworld.RepoKey, importworld.DevelopKey},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestProtectedWorktreeIsLockedAndOwnsAThread(t *testing.T) {
	w := importworld.NewWorld()
	w.Protected = []string{"develop"}
	w.Local["develop"] = true
	w.Repo(t, "")
	stored := w.Get(importworld.DevelopKey)
	spec := stored.Spec
	if spec.Style.Font != record.FontMono || spec.Style.TitleFrom != record.TitleFromLabel {
		t.Fatalf("style = %+v", spec.Style)
	}
	if spec.Style.Label != "develop" {
		t.Fatalf("style = %+v", spec.Style)
	}
	if *spec.Parent != importworld.RepoKey || *spec.Path != importworld.DevelopPath {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
	want := site.Folder{ID: stored.ID, Owner: importworld.DevelopKey, Kind: scope.KindWorktree}
	if len(w.Locks) != 1 || w.Locks[0] != want {
		t.Fatalf("locks = %v, want %v", w.Locks, want)
	}
	if !slices.Equal(w.Threads, []string{importworld.RepoKey, importworld.DevelopKey}) {
		t.Fatalf("threads = %v", w.Threads)
	}
	if !slices.Equal(w.CheckedOut, []string{importworld.DevelopPath}) {
		t.Fatalf("checked out = %v", w.CheckedOut)
	}
}

func TestProtectedWorktreeIsOfferedAgainOnceLocked(t *testing.T) {
	w := importworld.NewWorld()
	w.Protected = []string{"develop"}
	w.Local["develop"] = true
	w.Repo(t, "")
	want := []string{importworld.Space + " " + importworld.DevelopKey + " after 1 lock"}
	if !slices.Equal(w.Offered, want) {
		t.Fatalf("offered = %v, want %v", w.Offered, want)
	}
}

func TestProtectedWorktreeHintsStayFlat(t *testing.T) {
	w := importworld.NewWorld()
	w.Protected = []string{"release/1.0"}
	w.Local["release/1.0"] = true
	w.Repo(t, "")
	want := "/home/u/.crowbar/spaces/space-1/git/release-1.0.1"
	if !slices.Equal(w.CheckedOut, []string{want}) {
		t.Fatalf("checked out = %v", w.CheckedOut)
	}
}

func TestProtectedWorktreeFailureIsLoggedAndTheImportStands(t *testing.T) {
	w := importworld.NewWorld()
	w.Protected = []string{"develop"}
	w.Local["develop"] = true
	w.AddErr = w.Boom
	key, err := newAdder(w).Add(locale.Request{Space: importworld.Space, Path: importworld.RepoPath})
	if err != nil || key != importworld.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if len(w.Warnings) != 1 || !slices.Equal(w.Keys(), []string{importworld.RepoKey}) {
		t.Fatalf("warnings = %v keys = %v", w.Warnings, w.Keys())
	}
}

func TestProtectedWorktreesAreNotProvisionedTwice(t *testing.T) {
	w := importworld.NewWorld()
	w.Protected = []string{"develop", "main"}
	w.Local["develop"] = true
	w.Local["main"] = true
	parent := importworld.RepoKey
	path := importworld.DevelopPath
	top := importworld.RepoPath
	_, _ = w.Upsert(importworld.Space, record.Spec{Key: importworld.RepoKey, Path: &top}, 0)
	_, _ = w.Upsert(importworld.Space, record.Spec{
		Key:    importworld.DevelopKey,
		Parent: &parent,
		Path:   &path,
		Style:  record.Style{Label: "develop"},
	}, 0)
	_, _ = w.Upsert(importworld.Space, record.Spec{Key: importworld.RepoKey + "/branch:main"}, 0)
	w.Repo(t, "")
	if len(w.CheckedOut) != 0 || len(w.Locks) != 0 {
		t.Fatalf("provisioned again: %v %v", w.CheckedOut, w.Locks)
	}
}
