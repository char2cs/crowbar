package match_test

import (
	"testing"
)

func TestNestedPatternsAreRewrittenRelative(t *testing.T) {
	tests := []PatternCase{
		{
			Name:     "nested gitignore is rewritten",
			Checkout: Repo(),
			Files:    map[string]string{RepoRoot + "/web/.gitignore": "dist\n/out\nsrc/gen\n!keep\n"},
			Want:     []string{"/web/**/dist", "/web/out", "/web/src/gen", "!/web/**/keep", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}
