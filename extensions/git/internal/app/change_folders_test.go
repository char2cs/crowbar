package app_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type statusView struct {
	Branch string  `json:"branch"`
	Parent *string `json:"parent"`
	Merge  *struct {
		Parent *string `json:"parent"`
	} `json:"merge"`
}

func TestStatusReadsTheFolderAndItsOwnedParentFromTheTree(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(t *testing.T, w *testWorld) (key string)
		wantBranch string
		wantParent string
		wantKind   guest.ErrorKind
	}{
		{
			name:       "a repository has no parent",
			setup:      func(t *testing.T, w *testWorld) string { w.seedRepo(t); return w.repoKey() },
			wantBranch: "main",
		},
		{
			name: "a worktree reports the branch of its owned parent",
			setup: func(t *testing.T, w *testWorld) string {
				w.seedRepo(t)
				key, _ := w.seedWorktree(t, "feat")
				return key
			},
			wantBranch: "feat",
			wantParent: "main",
		},
		{
			name:     "a folder the tree does not know is refused",
			setup:    func(*testing.T, *testWorld) string { return "repo:/nowhere" },
			wantKind: guest.KindRefused,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newTestWorld(t)
			key := tc.setup(t, w)
			result, err := w.router.Action("git.status", guest.Call{SpaceID: testSpace, FolderKey: key}, "")
			if tc.wantKind != "" {
				if guest.AsError(err).Kind != tc.wantKind {
					t.Fatalf("err = %v, want kind %s", err, tc.wantKind)
				}
				return
			}
			if err != nil {
				t.Fatalf("status: %v", err)
			}
			var view statusView
			if err = json.Unmarshal([]byte(result.Value), &view); err != nil {
				t.Fatalf("payload %q: %v", result.Value, err)
			}
			if view.Branch != tc.wantBranch || parentOf(view) != tc.wantParent {
				t.Fatalf("payload = %s, want branch %q parent %q", result.Value, tc.wantBranch, tc.wantParent)
			}
		})
	}
}

func parentOf(view statusView) string {
	if view.Parent == nil {
		return ""
	}
	return *view.Parent
}
