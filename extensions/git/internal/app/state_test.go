package app_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type lockCase struct {
	name       string
	action     string
	wantLocked bool
}

func (tc lockCase) in(
	w *testWorld,
	call invocation.Call,
	target fake.Target,
) func(t *testing.T) {
	return func(t *testing.T) {
		if _, err := w.router.Action(tc.action, call, ""); err != nil {
			t.Fatalf("%s: %v", tc.action, err)
		}
		if got := writesDenied(w.host.Constraints.Rules(target)); got != tc.wantLocked {
			t.Fatalf("writes denied = %v, want %v", got, tc.wantLocked)
		}
	}
}

func writesDenied(rules []fake.Constraint) bool {
	return slices.ContainsFunc(rules, func(rule fake.Constraint) bool {
		return rule.On == "file-write" && rule.Effect == "deny"
	})
}

func TestLockActionsWriteAndLiftTheFolderConstraints(t *testing.T) {
	w := newTestWorld(t)
	w.seedRepo(t)
	key, id := w.seedWorktree(t, "feat")
	target := fake.Target{Kind: fake.TargetFolder, ID: id}
	call := invocation.Call{SpaceID: testSpace, FolderKey: key, FolderID: id}
	cases := []lockCase{
		{"lock", "git.lock", true},
		{"unlock", "git.unlock", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.in(w, call, target))
	}
}

func TestSpaceOpenedReconcilesTheRepositoryFoldersOfTheSpace(t *testing.T) {
	w := newTestWorld(t)
	w.seedRepo(t)
	if err := w.router.Event(invocation.Call{SpaceID: testSpace}, invocation.Event{Name: "space.opened"}); err != nil {
		t.Fatalf("space.opened: %v", err)
	}
	if listed, err := w.host.Folders.List(testSpace); err != nil || len(listed) == 0 {
		t.Fatalf("folders = %v, %v", listed, err)
	}
}
