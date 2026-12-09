package ignore_test

import "testing"

func TestNestedPatternsAreRewrittenRelative(t *testing.T) {
	tests := []patternCase{
		{
			name:     "nested gitignore is rewritten",
			checkout: repo(),
			files:    map[string]string{repoRoot + "/web/.gitignore": "dist\n/out\nsrc/gen\n!keep\n"},
			want:     []string{"/web/**/dist", "/web/out", "/web/src/gen", "!/web/**/keep", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}
