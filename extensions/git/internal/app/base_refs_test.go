package app_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestDiffBaseIsTheForkPointOfTheOwnedParent(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, w *testWorld) (key string, dir string)
		want  []string
	}{
		{
			name: "a repository diffs its working tree against HEAD",
			setup: func(t *testing.T, w *testWorld) (string, string) {
				w.seedRepo(t)
				w.repo.Write("scratch.txt", "new\n")
				return w.repoKey(), w.repo.Dir()
			},
			want: []string{"scratch.txt"},
		},
		{
			name: "a worktree diffs only what it changed since it left its parent",
			setup: func(t *testing.T, w *testWorld) (string, string) {
				w.seedRepo(t)
				key, _ := w.seedWorktree(t, "feat")
				w.repo.Write("only-in-parent.txt", "parent\n")
				return key, strings.TrimPrefix(key[strings.Index(key, "/wt:"):], "/wt:")
			},
			want: nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newTestWorld(t)
			key, dir := tc.setup(t, w)
			call := guest.Call{SpaceID: testSpace, FolderKey: key, CWD: dir}
			result, err := w.router.Action("git.diff", call, `{"view":"files"}`)
			if err != nil {
				t.Fatalf("diff: %v", err)
			}
			var files []struct {
				Path string `json:"path"`
			}
			if err = json.Unmarshal([]byte(result.Value), &files); err != nil {
				t.Fatalf("payload %q: %v", result.Value, err)
			}
			if len(files) != len(tc.want) || (len(files) == 1 && files[0].Path != tc.want[0]) {
				t.Fatalf("files = %s, want %v", result.Value, tc.want)
			}
		})
	}
}
