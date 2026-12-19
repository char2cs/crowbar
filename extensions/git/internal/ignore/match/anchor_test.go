package match_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fixture/collectfix"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fixture/rootfix"
)

func TestNestedPatternsAreRewrittenRelative(t *testing.T) {
	tests := []collectfix.PatternCase{
		{
			Name:     "nested gitignore is rewritten",
			Checkout: rootfix.Repo(),
			Files:    map[string]string{rootfix.RepoRoot + "/web/.gitignore": "dist\n/out\nsrc/gen\n!keep\n"},
			Want:     []string{"/web/**/dist", "/web/out", "/web/src/gen", "!/web/**/keep", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}
