package ignore_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
)

type patternCase struct {
	name     string
	checkout ignore.Checkout
	files    map[string]string
	want     []string
}

func (c patternCase) run(t *testing.T) {
	w := newWorld()
	w.files = c.files
	requireNoError(t, w.syncer().Sync(space, c.checkout))
	if got := w.patterns[c.checkout.Key]; !slices.Equal(got, c.want) {
		t.Fatalf("patterns = %q, want %q", got, c.want)
	}
}

func TestCollectReadsGitignoreAndExclude(t *testing.T) {
	tests := []patternCase{
		{
			name:     "root gitignore and exclude",
			checkout: repo(),
			files:    map[string]string{repoRoot + "/.gitignore": "# c\n\nnode_modules/\n*.log\r\n", repoRoot + "/.git/info/exclude": "secret\n"},
			want:     []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			name:     "linked worktree has no exclude and its git file is not read",
			checkout: tree(),
			files:    map[string]string{treeRoot + "/.gitignore": "a\n", treeRoot + "/.git": "gitdir: /x", treeRoot + "/.git/info/exclude": "secret\n"},
			want:     []string{"a", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}
