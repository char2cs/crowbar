package app_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type baseCase struct {
	name  string
	setup func(t *testing.T, w *testWorld) invocation.Call
	want  []string
}

func changedPaths(
	t *testing.T,
	value string,
) (paths []string) {
	var files []struct {
		Path string `json:"path"`
	}
	if err := codec.DecodeJSON([]byte(value), &files); err != nil {
		t.Fatalf("payload %q: %v", value, err)
	}
	for _, file := range files {
		paths = append(paths, file.Path)
	}
	return paths
}

func (tc baseCase) run(t *testing.T) {
	w := newTestWorld(t)
	call := tc.setup(t, w)
	result, err := w.router.Action("git.diff", call, `{"view":"files"}`)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	got := changedPaths(t, result.Value)
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %v, want %v", got, tc.want)
	}
}

func repositoryWithAScratchFile(
	t *testing.T,
	w *testWorld,
) invocation.Call {
	w.seedRepo(t)
	w.repo.Write("scratch.txt", "new\n")
	return invocation.Call{SpaceID: testSpace, FolderKey: w.repoKey(), CWD: w.repo.Dir()}
}

func worktreeBesideAChangedParent(
	t *testing.T,
	w *testWorld,
) invocation.Call {
	w.seedRepo(t)
	key, _ := w.seedWorktree(t, "feat")
	w.repo.Write("only-in-parent.txt", "parent\n")
	return invocation.Call{SpaceID: testSpace, FolderKey: key, CWD: worktreePath(key)}
}

func TestDiffBaseIsTheForkPointOfTheOwnedParent(t *testing.T) {
	cases := []baseCase{
		{"a repository diffs its working tree against HEAD", repositoryWithAScratchFile, []string{"scratch.txt"}},
		{"a worktree diffs only what it changed since it left its parent", worktreeBesideAChangedParent, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
