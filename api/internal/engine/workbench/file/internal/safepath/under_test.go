package safepath

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsUnder(t *testing.T) {
	tests := []struct {
		name string
		path string
		root string
		want bool
	}{
		{name: "the root itself", path: "/a/b", root: "/a/b", want: true},
		{name: "a descendant", path: "/a/b/c/d", root: "/a/b", want: true},
		{name: "a sibling sharing the prefix", path: "/a/bc", root: "/a/b", want: false},
		{name: "an ancestor", path: "/a", root: "/a/b", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Under(tt.path, tt.root))
		})
	}
}
