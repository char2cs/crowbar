package match_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fake/world"
)

func TestNestedPatternsAreRewrittenRelative(t *testing.T) {
	tests := []world.PatternCase{
		{
			Name:     "nested gitignore is rewritten",
			Checkout: world.Repo(),
			Files:    map[string]string{world.RepoRoot + "/web/.gitignore": "dist\n/out\nsrc/gen\n!keep\n"},
			Want:     []string{"/web/**/dist", "/web/out", "/web/src/gen", "!/web/**/keep", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}
