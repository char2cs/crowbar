package collect_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fake/world"
)

func TestCollectReadsGitignoreAndExclude(t *testing.T) {
	tests := []world.PatternCase{
		{
			Name:     "root gitignore and exclude",
			Checkout: world.Repo(),
			Files:    map[string]string{world.RepoRoot + "/.gitignore": "# c\n\nnode_modules/\n*.log\r\n", world.RepoRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "linked worktree has no exclude and its git file is not read",
			Checkout: world.Tree(),
			Files:    map[string]string{world.TreeRoot + "/.gitignore": "a\n", world.TreeRoot + "/.git": "gitdir: /x", world.TreeRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"a", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}
