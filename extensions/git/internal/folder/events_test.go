package folder_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestEventsKeysAreTheRoutedNames(t *testing.T) {
	got := make([]string, 0, 5)
	for name := range newWorld().service().Events() {
		got = append(got, name)
	}
	slices.Sort(got)
	want := []string{"extension.activated", "fs.changed", "permission.granted", "setting.changed", "space.opened"}
	if !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestOpeningEventsReconcileThenRefreshEveryRepoTree(t *testing.T) {
	for _, name := range []string{"space.opened", "extension.activated", "permission.granted"} {
		w := newWorld()
		repo := w.addRepo()
		gone := w.addWorktree("/gone", "gone")
		w.present["/gone"] = false
		live := w.addWorktree(wtPath, "feat")
		w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
		err := w.service().Events()[name](invocation.Call{SpaceID: space}, invocation.Event{Name: name})
		requireNoError(t, err)
		if !slices.Equal(w.removed, []string{gone.Spec.Key}) {
			t.Fatalf("%s removed = %v", name, w.removed)
		}
		got := slices.Clone(w.refreshed)
		slices.Sort(got)
		want := []string{repo.Spec.Key, live.Spec.Key}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("%s refreshed = %v, want %v", name, got, want)
		}
	}
}

func TestFsChangedRefreshesOnlyTheSignalledFolder(t *testing.T) {
	w := newWorld()
	w.addRepo()
	live := w.addWorktree(wtPath, "feat")
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	call := invocation.Call{SpaceID: space, FolderKey: live.Spec.Key}
	requireNoError(t, w.service().Events()["fs.changed"](call, invocation.Event{Name: "fs.changed"}))
	if !slices.Equal(w.refreshed, []string{live.Spec.Key}) {
		t.Fatalf("refreshed = %v", w.refreshed)
	}
}

func TestEventsWithoutContextAreInvalid(t *testing.T) {
	cases := map[string]invocation.Call{
		"space.opened":        {},
		"extension.activated": {},
		"permission.granted":  {},
		"fs.changed":          {SpaceID: space},
		"setting.changed":     {},
	}
	for name, call := range cases {
		err := newWorld().service().Events()[name](call, invocation.Event{Name: name})
		if problem.AsError(err).Kind != problem.KindInvalid {
			t.Fatalf("%s = %v, want invalid", name, err)
		}
	}
}

func TestSettingChangedRefreshesEveryRepoTreeWithoutReconciling(t *testing.T) {
	w := newWorld()
	w.addRepo()
	w.addWorktree("/gone", "gone")
	w.present["/gone"] = false
	call := invocation.Call{SpaceID: space}
	requireNoError(t, w.service().Events()["setting.changed"](call, invocation.Event{Name: "setting.changed"}))
	want := []string{owner.RepoKey(repoRoot), owner.WorktreeKey(repoRoot, "/gone")}
	slices.Sort(want)
	got := slices.Clone(w.refreshed)
	slices.Sort(got)
	if !slices.Equal(got, want) || len(w.removed) != 0 {
		t.Fatalf("refreshed = %v removed = %v", got, w.removed)
	}
}
