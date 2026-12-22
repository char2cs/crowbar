package folder_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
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

const (
	baseTree  = "/trees/base"
	childTree = "/trees/child"
	otherTree = "/trees/other"
)

type branched struct {
	world *world
	repo  store.Entry
	names map[string]string
}

func nestedRepo() (
	held branched,
) {
	w := newWorld()
	repo := w.addRepo()
	held = branched{world: w, repo: repo, names: map[string]string{repo.Spec.Key: "repo"}}
	w.worktrees = []folderrepo.Worktree{{Path: repoRoot, Branch: "main"}}
	held.plant("base", baseTree, "topic/base", repo.Spec.Key)
	held.plant("child", childTree, "leaf", owner.WorktreeKey(repoRoot, baseTree))
	held.plant("other", otherTree, "topic/other", repo.Spec.Key)
	w.files[repoRoot+"/.git/worktrees/unowned/gitdir"] = "/elsewhere/.git\n"
	return held
}

func (b branched) plant(
	name string,
	path string,
	branch string,
	parent string,
) {
	tree := b.world.addWorktree(path, branch)
	tree.Spec.Parent = &parent
	b.world.folders[tree.Spec.Key] = tree
	b.names[tree.Spec.Key] = name
	b.world.worktrees = append(b.world.worktrees, folderrepo.Worktree{Path: path, Branch: branch})
	b.world.files[repoRoot+"/.git/worktrees/"+name+"/gitdir"] = path + "/.git\n"
}

func (b branched) reread() string {
	read := map[string]bool{}
	for _, key := range b.world.refreshed {
		read[b.names[key]] = true
	}
	got := []string{}
	for _, name := range []string{"repo", "base", "child", "other"} {
		if read[name] {
			got = append(got, name)
		}
	}
	return strings.Join(got, " ")
}

func TestFsChangedOfARepoRereadsOnlyTheWorktreesTheChangeCanReach(t *testing.T) {
	const all = "repo base child other"
	tests := []struct {
		path string
		want string
	}{
		{path: ".git/refs/heads/topic/base", want: "repo base child"},
		{path: ".git/refs/heads/topic/other", want: "repo other"},
		{path: ".git/refs/heads/topic", want: all},
		{path: ".git/refs/heads/main", want: "repo base other"},
		{path: ".git/refs/heads/unrelated", want: "repo"},
		{path: ".git/worktrees/base/HEAD", want: "repo base child"},
		{path: ".git/worktrees/other", want: "repo other"},
		{path: ".git/worktrees/unowned", want: "repo"},
		{path: ".git/worktrees/gone", want: all},
		{path: ".git/worktrees", want: all},
		{path: ".git/index", want: "repo"},
		{path: ".git/HEAD", want: all},
		{path: ".git/refs/remotes/origin/main", want: all},
		{path: ".git/info/exclude", want: all},
		{path: ".git/packed-refs", want: all},
		{path: "src/main.go", want: "repo"},
		{path: "Cargo.lock", want: "repo"},
		{path: ".git/refs/heads/topic/base.lock", want: ""},
		{path: ".git/index.lock", want: ""},
		{path: ".git/FETCH_HEAD", want: ""},
		{path: ".git/worktrees/base/FETCH_HEAD", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			requireReread(t, tc.path, tc.want)
		})
	}
}

func requireReread(
	t *testing.T,
	path string,
	want string,
) {
	t.Helper()
	held := nestedRepo()
	call := invocation.Call{SpaceID: space, FolderKey: held.repo.Spec.Key}
	event := invocation.Event{Name: "fs.changed", Payload: `{"path":"` + path + `","type":"created"}`}
	requireNoError(t, held.world.service().Events()["fs.changed"](call, event))
	if got := held.reread(); got != want {
		t.Fatalf("reread = %q, want %q", got, want)
	}
	offered := len(held.world.offered)
	if want != "" && offered != len(held.names) {
		t.Fatalf("offered = %d rows, want %d", offered, len(held.names))
	}
}

func TestFsChangedRejectsAnUnreadablePayload(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	call := invocation.Call{SpaceID: space, FolderKey: repo.Spec.Key}
	err := w.service().Events()["fs.changed"](call, invocation.Event{Name: "fs.changed", Payload: "{"})
	if err == nil {
		t.Fatal("want an error")
	}
}
