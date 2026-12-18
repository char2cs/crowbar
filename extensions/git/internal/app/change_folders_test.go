package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type statusView struct {
	Branch string  `json:"branch"`
	Parent *string `json:"parent"`
}

type statusCase struct {
	name       string
	setup      func(t *testing.T, w *testWorld) string
	wantBranch string
	wantParent string
	wantKind   problem.ErrorKind
}

func parentOf(view statusView) string {
	if view.Parent == nil {
		return ""
	}
	return *view.Parent
}

func (tc statusCase) run(t *testing.T) {
	w := newTestWorld(t)
	key := tc.setup(t, w)
	result, err := w.router.Action("git.status", invocation.Call{SpaceID: testSpace, FolderKey: key}, "")
	if tc.wantKind != "" {
		if problem.AsError(err).Kind != tc.wantKind {
			t.Fatalf("err = %v, want kind %s", err, tc.wantKind)
		}
		return
	}
	var view statusView
	if err != nil || codec.DecodeJSON([]byte(result.Value), &view) != nil {
		t.Fatalf("status = %q, %v", result.Value, err)
	}
	if view.Branch != tc.wantBranch || parentOf(view) != tc.wantParent {
		t.Fatalf("payload = %s, want branch %q parent %q", result.Value, tc.wantBranch, tc.wantParent)
	}
}

func repositoryFolder(
	t *testing.T,
	w *testWorld,
) string {
	w.seedRepo(t)
	return w.repoKey()
}

func worktreeFolder(
	t *testing.T,
	w *testWorld,
) string {
	w.seedRepo(t)
	key, _ := w.seedWorktree(t, "feat")
	return key
}

func unknownFolder(
	*testing.T,
	*testWorld,
) string {
	return "repo:/nowhere"
}

func TestStatusReadsTheFolderAndItsOwnedParentFromTheTree(t *testing.T) {
	cases := []statusCase{
		{name: "a repository has no parent", setup: repositoryFolder, wantBranch: "main"},
		{name: "a worktree reports the branch of its owned parent", setup: worktreeFolder, wantBranch: "feat", wantParent: "main"},
		{name: "a folder the tree does not know is refused", setup: unknownFolder, wantKind: problem.KindRefused},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
