package open_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
)

func TestCheck(t *testing.T) {
	targets := open.Targets{Modals: []string{"m"}, IDETabs: []string{"t"}, Sidebars: []string{"s"}}
	tests := []struct {
		name  string
		opens open.Opens
		bad   bool
	}{
		{"modal", open.Opens{Modal: "m"}, false},
		{"modal with on-close and when", open.Opens{Modal: "m", OnClose: "a.x", When: "work-at-risk"}, false},
		{"tab", open.Opens{IDETab: "t"}, false},
		{"sidebar", open.Opens{Sidebar: "s"}, false},
		{"new thread", open.Opens{NewThread: &open.NewThreadOpen{Mode: "import"}}, false},
		{"nothing", open.Opens{}, true},
		{"two targets", open.Opens{Modal: "m", IDETab: "t"}, true},
		{"on-close without a modal", open.Opens{IDETab: "t", OnClose: "a.x"}, true},
		{"unknown when", open.Opens{Modal: "m", When: "always"}, true},
		{"undeclared modal", open.Opens{Modal: "x"}, true},
		{"undeclared tab", open.Opens{IDETab: "x"}, true},
		{"undeclared sidebar", open.Opens{Sidebar: "x"}, true},
		{"unknown mode", open.Opens{NewThread: &open.NewThreadOpen{Mode: "clone"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := open.Check(targets, "k", &tt.opens)

			if tt.bad {
				require.ErrorIs(t, err, check.ErrRejected)
				return
			}
			require.NoError(t, err)
		})
	}
}
