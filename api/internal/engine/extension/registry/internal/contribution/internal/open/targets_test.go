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
		opens open.Contribution
		want  error
	}{
		{"modal", open.Contribution{Modal: "m"}, nil},
		{"modal with on-close and when", open.Contribution{Modal: "m", OnClose: "a.x", When: "work-at-risk"}, nil},
		{"tab", open.Contribution{IDETab: "t"}, nil},
		{"sidebar", open.Contribution{Sidebar: "s"}, nil},
		{"new thread", open.Contribution{NewThread: &open.NewThread{Mode: "import"}}, nil},
		{"nothing", open.Contribution{}, check.ErrRejected},
		{"two targets", open.Contribution{Modal: "m", IDETab: "t"}, check.ErrRejected},
		{"on-close without a modal", open.Contribution{IDETab: "t", OnClose: "a.x"}, check.ErrRejected},
		{"unknown when", open.Contribution{Modal: "m", When: "always"}, check.ErrRejected},
		{"undeclared modal", open.Contribution{Modal: "x"}, check.ErrRejected},
		{"undeclared tab", open.Contribution{IDETab: "x"}, check.ErrRejected},
		{"undeclared sidebar", open.Contribution{Sidebar: "x"}, check.ErrRejected},
		{"unknown mode", open.Contribution{NewThread: &open.NewThread{Mode: "clone"}}, check.ErrRejected},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := open.Check(targets, "k", &tt.opens)

			require.ErrorIs(t, err, tt.want)
		})
	}
}
