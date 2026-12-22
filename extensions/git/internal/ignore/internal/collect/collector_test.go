package collect_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/ignorefile"
)

func TestCollectReadsGitignoreAndExclude(t *testing.T) {
	tests := []ignorefile.PatternCase{
		{
			Name:     "root gitignore and exclude",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/.gitignore": "# c\n\nnode_modules/\n*.log\r\n", ignorefile.RepoRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "linked worktree has no exclude and its git file is not read",
			Checkout: ignorefile.Tree(),
			Files:    map[string]string{ignorefile.TreeRoot + "/.gitignore": "a\n", ignorefile.TreeRoot + "/.git": "gitdir: /x", ignorefile.TreeRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"a", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}
