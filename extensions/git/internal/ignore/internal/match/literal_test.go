package match_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/match"
)

func TestLiteralNamesMatchOnlyThemselves(t *testing.T) {
	cases := []struct {
		name  string
		other string
	}{
		{name: "plain dir", other: "plain-dir"},
		{name: "app/[id]", other: "app/i"},
		{name: "a*b", other: "axxb"},
		{name: "what?", other: "whats"},
		{name: `back\slash`, other: "backslash"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pattern := []string{"/" + match.Literal(tc.name) + "/"}
			if !match.Ignored(pattern, tc.name) {
				t.Fatalf("%q does not match itself", pattern[0])
			}
			if match.Ignored(pattern, tc.other) {
				t.Fatalf("%q also matches %q", pattern[0], tc.other)
			}
		})
	}
}
