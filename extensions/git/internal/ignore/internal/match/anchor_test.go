package match_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/ignorefile"
)

func TestNestedPatternsAreRewrittenRelative(t *testing.T) {
	tests := []ignorefile.PatternCase{
		{
			Name:     "nested gitignore is rewritten",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/web/.gitignore": "dist\n/out\nsrc/gen\n!keep\n"},
			Want:     []string{"/web/**/dist", "/web/out", "/web/src/gen", "!/web/**/keep", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}
