package file

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWatchPatterns(
	t *testing.T,
) {
	tests := []struct {
		name    string
		root    string
		sources []Source
		want    []string
	}{
		{"source at root is passed unchanged", "/r", []Source{{Base: "/r", Lines: []string{"a", "# c", "!b/"}}}, []string{"a", "# c", "!b/"}},
		{"unanchored pattern below root matches at any depth under it", "/r", []Source{{Base: "/r/wt", Lines: []string{"node_modules"}}}, []string{"wt/**/node_modules"}},
		{"anchored pattern below root is prefixed", "/r", []Source{{Base: "/r/wt", Lines: []string{"/build", "src/gen"}}}, []string{"wt/build", "wt/src/gen"}},
		{"negation and directory marker survive", "/r", []Source{{Base: "/r/a/b", Lines: []string{"!keep/", "out/"}}}, []string{"!a/b/**/keep/", "a/b/**/out/"}},
		{"blank and comment lines are dropped below root", "/r", []Source{{Base: "/r/wt", Lines: []string{"", "# x", "  ", "/"}}}, nil},
		{"source above root is not passed", "/r/wt", []Source{{Base: "/r", Lines: []string{"x"}}}, nil},
		{"sibling with shared prefix is not passed", "/r", []Source{{Base: "/r-other", Lines: []string{"x"}}}, nil},
		{"sources keep their order", "/r", []Source{{Base: "/r/a", Lines: []string{"x"}}, {Base: "/r", Lines: []string{"y"}}}, []string{"a/**/x", "y"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, watchPatterns(tc.root, tc.sources))
		})
	}
}
