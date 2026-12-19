package collect_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/testutil"
)

func TestCollectReadsGitignoreAndExclude(t *testing.T) {
	tests := []testutil.PatternCase{
		{
			Name:     "root gitignore and exclude",
			Checkout: testutil.Repo(),
			Files:    map[string]string{testutil.RepoRoot + "/.gitignore": "# c\n\nnode_modules/\n*.log\r\n", testutil.RepoRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "linked worktree has no exclude and its git file is not read",
			Checkout: testutil.Tree(),
			Files:    map[string]string{testutil.TreeRoot + "/.gitignore": "a\n", testutil.TreeRoot + "/.git": "gitdir: /x", testutil.TreeRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"a", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}
