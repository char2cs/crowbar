package collect_test

import (
	"testing"
)

func TestCollectReadsGitignoreAndExclude(t *testing.T) {
	tests := []PatternCase{
		{
			Name:     "root gitignore and exclude",
			Checkout: Repo(),
			Files:    map[string]string{RepoRoot + "/.gitignore": "# c\n\nnode_modules/\n*.log\r\n", RepoRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "linked worktree has no exclude and its git file is not read",
			Checkout: Tree(),
			Files:    map[string]string{TreeRoot + "/.gitignore": "a\n", TreeRoot + "/.git": "gitdir: /x", TreeRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"a", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}
