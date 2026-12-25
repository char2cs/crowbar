package world_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/tests/world"
)

type seedCase struct {
	name   string
	branch string
}

func (tc seedCase) run(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	key, id := w.SeedWorktree(t, tc.branch)
	if id == "" || world.WorktreePath(key) == "" {
		t.Fatalf("key = %q, id = %q", key, id)
	}
	if filepath.Base(world.WorktreePath(key)) != tc.branch {
		t.Fatalf("worktree path = %q", world.WorktreePath(key))
	}
	if _, found := w.Host.Folders.Find(world.Space, key); !found {
		t.Fatalf("folder %q not seeded", key)
	}
}

func TestWorldSeedsRepoAndWorktreeFolders(t *testing.T) {
	cases := []seedCase{
		{name: "feature branch", branch: "feat"},
		{name: "fix branch", branch: "fix"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestWorldBuildsARouter(t *testing.T) {
	w := world.New(t)
	if w.Router == nil || w.RepoKey() != "repo:"+w.Repo.Dir() {
		t.Fatal("world not wired")
	}
}

const listingsOfARefresh = 6

func TestARefreshListsTheFoldersNoMoreForHavingWorktrees(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	for _, branch := range []string{"one", "two", "three"} {
		w.SeedWorktree(t, branch)
	}

	err := w.Router.Event(invocation.Call{SpaceID: world.Space}, invocation.Event{Name: "space.opened"})

	if err != nil || w.Listed != listingsOfARefresh {
		t.Fatalf("listed %d times: %v", w.Listed, err)
	}
}
