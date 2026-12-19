package repoimport_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

const (
	developPath = "/home/u/.crowbar/spaces/space-1/git/develop.1"
	developKey  = repoKey + "/wt:" + developPath
)

type protectedCase struct {
	name  string
	setup func(w *world)
	keys  []string
}

func (c protectedCase) run(t *testing.T) {
	w := newWorld()
	c.setup(w)
	w.repo(t, "")
	if got := w.keys(); !slices.Equal(got, c.keys) {
		t.Fatalf("keys = %v, want %v", got, c.keys)
	}
}

func TestProtectedWorktreeProvisioning(t *testing.T) {
	tests := []protectedCase{
		{
			name:  "a missing branch is skipped",
			setup: func(w *world) { w.protected = []string{"develop"} },
			keys:  []string{repoKey},
		},
		{
			name:  "a local branch gets a worktree",
			setup: func(w *world) { w.protected = []string{"develop"}; w.local["develop"] = true },
			keys:  []string{repoKey, developKey},
		},
		{
			name:  "a branch only on origin gets a worktree",
			setup: func(w *world) { w.protected = []string{"develop"}; w.tracking["develop"] = true },
			keys:  []string{repoKey, developKey},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestProtectedWorktreeIsLockedAndOwnsAThread(t *testing.T) {
	w := newWorld()
	w.protected = []string{"develop"}
	w.local["develop"] = true
	w.repo(t, "")
	stored := w.get(developKey)
	spec := stored.Spec
	if spec.Style.Font != record.FontMono || spec.Style.TitleFrom != record.TitleFromLabel {
		t.Fatalf("style = %+v", spec.Style)
	}
	if spec.Style.Label != "develop" {
		t.Fatalf("style = %+v", spec.Style)
	}
	if *spec.Parent != repoKey || *spec.Path != developPath {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
	want := lock.Folder{ID: stored.ID, Owner: developKey, Kind: lock.KindWorktree}
	if len(w.locks) != 1 || w.locks[0] != want {
		t.Fatalf("locks = %v, want %v", w.locks, want)
	}
	if !slices.Equal(w.threads, []string{repoKey, developKey}) {
		t.Fatalf("threads = %v", w.threads)
	}
	if !slices.Equal(w.checkedOut, []string{developPath}) {
		t.Fatalf("checked out = %v", w.checkedOut)
	}
}

func TestProtectedWorktreeHintsStayFlat(t *testing.T) {
	w := newWorld()
	w.protected = []string{"release/1.0"}
	w.local["release/1.0"] = true
	w.repo(t, "")
	want := "/home/u/.crowbar/spaces/space-1/git/release-1.0.1"
	if !slices.Equal(w.checkedOut, []string{want}) {
		t.Fatalf("checked out = %v", w.checkedOut)
	}
}

func TestProtectedWorktreeFailureIsLoggedAndTheImportStands(t *testing.T) {
	w := newWorld()
	w.protected = []string{"develop"}
	w.local["develop"] = true
	w.addErr = errBoom
	key, err := w.service().Add(repoimport.Request{Space: space, Path: repoPath})
	if err != nil || key != repoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if len(w.warnings) != 1 || !slices.Equal(w.keys(), []string{repoKey}) {
		t.Fatalf("warnings = %v keys = %v", w.warnings, w.keys())
	}
}

func TestProtectedWorktreesAreNotProvisionedTwice(t *testing.T) {
	w := newWorld()
	w.protected = []string{"develop", "main"}
	w.local["develop"] = true
	w.local["main"] = true
	parent := repoKey
	path := developPath
	top := repoPath
	_, _ = w.Upsert(space, record.Spec{Key: repoKey, Path: &top}, 0)
	_, _ = w.Upsert(space, record.Spec{
		Key:    developKey,
		Parent: &parent,
		Path:   &path,
		Style:  record.Style{Label: "develop"},
	}, 0)
	_, _ = w.Upsert(space, record.Spec{Key: repoKey + "/branch:main"}, 0)
	w.repo(t, "")
	if len(w.checkedOut) != 0 || len(w.locks) != 0 {
		t.Fatalf("provisioned again: %v %v", w.checkedOut, w.locks)
	}
}
