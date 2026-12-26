package layout_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
)

func TestRelative(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "nested file", path: "ui/index.html", want: true},
		{name: "single file", path: "manifest.yaml", want: true},
		{name: "dot", path: ".", want: false},
		{name: "absolute", path: "/etc/passwd", want: false},
		{name: "parent escape", path: "../secret", want: false},
		{name: "backslash", path: `ui\index.html`, want: false},
		{name: "empty", path: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, layout.Relative(tt.path))
		})
	}
}
