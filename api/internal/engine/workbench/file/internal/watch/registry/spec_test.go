package registry

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpec_Same(t *testing.T) {
	base := Spec{Key: "k", Root: "/p", IgnoreGlobs: []string{"a"}, IgnorePatterns: []string{"b"}}
	tests := []struct {
		name  string
		other Spec
		want  bool
	}{
		{name: "identical", other: base, want: true},
		{name: "key is not compared", other: Spec{Key: "z", Root: "/p", IgnoreGlobs: []string{"a"}, IgnorePatterns: []string{"b"}}, want: true},
		{name: "root differs", other: Spec{Root: "/q", IgnoreGlobs: []string{"a"}, IgnorePatterns: []string{"b"}}},
		{name: "globs differ", other: Spec{Root: "/p", IgnoreGlobs: []string{"c"}, IgnorePatterns: []string{"b"}}},
		{name: "patterns differ", other: Spec{Root: "/p", IgnoreGlobs: []string{"a"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, base.same(tt.other))
		})
	}
}
