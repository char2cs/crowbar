package collect_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fixture/collectfix"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fixture/rootfix"
)

func TestCollectReadsGitignoreAndExclude(t *testing.T) {
	tests := []collectfix.PatternCase{
		{
			Name:     "root gitignore and exclude",
			Checkout: rootfix.Repo(),
			Files:    map[string]string{rootfix.RepoRoot + "/.gitignore": "# c\n\nnode_modules/\n*.log\r\n", rootfix.RepoRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "linked worktree has no exclude and its git file is not read",
			Checkout: rootfix.Tree(),
			Files:    map[string]string{rootfix.TreeRoot + "/.gitignore": "a\n", rootfix.TreeRoot + "/.git": "gitdir: /x", rootfix.TreeRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"a", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}
