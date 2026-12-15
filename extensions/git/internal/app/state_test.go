package app_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestLockActionsWriteAndLiftTheFolderConstraints(t *testing.T) {
	w := newTestWorld(t)
	w.seedRepo(t)
	key, id := w.seedWorktree(t, "feat")
	target := fake.Target{Kind: fake.TargetFolder, ID: id}
	call := guest.Call{SpaceID: testSpace, FolderKey: key, FolderID: id}
	cases := []struct {
		name       string
		action     string
		wantLocked bool
	}{
		{"lock", "git.lock", true},
		{"unlock", "git.unlock", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := w.router.Action(tc.action, call, ""); err != nil {
				t.Fatalf("%s: %v", tc.action, err)
			}
			if locked := writesDenied(w.host.Constraints.Rules(target)); locked != tc.wantLocked {
				t.Fatalf("rules = %v, want locked %v", w.host.Constraints.Rules(target), tc.wantLocked)
			}
		})
	}
}

func TestSpaceOpenedReconcilesTheRepositoryFoldersOfTheSpace(t *testing.T) {
	w := newTestWorld(t)
	w.seedRepo(t)
	event := guest.Event{Name: "space.opened"}
	if err := w.router.Event(guest.Call{SpaceID: testSpace}, event); err != nil {
		t.Fatalf("space.opened: %v", err)
	}
	listed, err := w.host.Folders.List(testSpace)
	if err != nil || len(listed) == 0 {
		t.Fatalf("folders = %v, %v", listed, err)
	}
}

func writesDenied(rules []fake.Constraint) bool {
	return slices.ContainsFunc(rules, func(rule fake.Constraint) bool {
		return rule.On == "file-write" && rule.Effect == "deny"
	})
}
