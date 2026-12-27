package folder_test

import (
	"slices"
	"testing"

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

func TestAnOpeningEventOnlyHandsOverEveryRow(t *testing.T) {
	for _, name := range []string{"space.opened", "extension.activated", "permission.granted", "setting.changed"} {
		w := newWorld()
		first := w.addWorktree(wtPath, "feat")
		repo := w.addRepo()
		requireNoError(t, w.event(name, ""))
		if want := []string{repo.Spec.Key, first.Spec.Key}; !slices.Equal(w.waiting, want) || len(w.refreshed) != 0 {
			t.Fatalf("%s: waiting = %v, refreshed = %v", name, w.waiting, w.refreshed)
		}
	}
}

func TestHandedOverRowsAreRefreshedAndGoneOnesRemoved(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	gone := w.addWorktree("/gone", "gone")
	w.present["/gone"] = false
	live := w.addWorktree(wtPath, "feat")
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	requireNoError(t, w.opened())
	if !slices.Equal(w.removed, []string{gone.Spec.Key}) {
		t.Fatalf("removed = %v", w.removed)
	}
	if want := []string{repo.Spec.Key, live.Spec.Key}; !slices.Equal(w.offeredKeys(), want) {
		t.Fatalf("shown = %v, want %v", w.offeredKeys(), want)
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
