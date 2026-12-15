package worktree_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type rootsCase struct {
	name      string
	roots     []string
	path      string
	wantOwned bool
}

func (c rootsCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(worktree.Request) worktree.Result {
		return okReply("")
	}}
	worktree.New(runner, &recorder{}, rootsOf(c.roots...)).Remove("/repo", c.path)
	requireEqual(t, len(runner.requests) == 1, c.wantOwned)
}

func TestRootsDecideWhichWorktreesAreCrowbarsOwn(t *testing.T) {
	cases := []rootsCase{
		{name: "under a root", roots: []string{"/h/projects"}, path: "/h/projects/a/b", wantOwned: true},
		{name: "under the second root", roots: []string{"/h/projects", "/h/git"}, path: "/h/git/feat.2", wantOwned: true},
		{name: "root given with a trailing slash", roots: []string{"/h/projects/"}, path: "/h/projects/a", wantOwned: true},
		{name: "path needs cleaning", roots: []string{"/h/projects"}, path: "/h/projects/x/../a", wantOwned: true},
		{name: "the root itself", roots: []string{"/h/projects"}, path: "/h/projects"},
		{name: "a sibling sharing the prefix", roots: []string{"/h/projects"}, path: "/h/projects2/a"},
		{name: "dot-dot escapes the root", roots: []string{"/h/projects"}, path: "/h/projects/../elsewhere"},
		{name: "no roots", path: "/h/projects/a"},
		{name: "empty path", roots: []string{"/h/projects"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func noRoots() []string {
	return nil
}

func rootsOf(roots ...string) worktree.Roots {
	return func() []string {
		return roots
	}
}
