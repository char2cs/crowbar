package match_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/testutil"
)

func TestNestedPatternsAreRewrittenRelative(t *testing.T) {
	tests := []testutil.PatternCase{
		{
			Name:     "nested gitignore is rewritten",
			Checkout: testutil.Repo(),
			Files:    map[string]string{testutil.RepoRoot + "/web/.gitignore": "dist\n/out\nsrc/gen\n!keep\n"},
			Want:     []string{"/web/**/dist", "/web/out", "/web/src/gen", "!/web/**/keep", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}
