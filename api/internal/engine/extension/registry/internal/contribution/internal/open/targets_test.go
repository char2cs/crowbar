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
		bad   bool
	}{
		{"modal", open.Contribution{Modal: "m"}, false},
		{"modal with on-close and when", open.Contribution{Modal: "m", OnClose: "a.x", When: "work-at-risk"}, false},
		{"tab", open.Contribution{IDETab: "t"}, false},
		{"sidebar", open.Contribution{Sidebar: "s"}, false},
		{"new thread", open.Contribution{NewThread: &open.NewThread{Mode: "import"}}, false},
		{"nothing", open.Contribution{}, true},
		{"two targets", open.Contribution{Modal: "m", IDETab: "t"}, true},
		{"on-close without a modal", open.Contribution{IDETab: "t", OnClose: "a.x"}, true},
		{"unknown when", open.Contribution{Modal: "m", When: "always"}, true},
		{"undeclared modal", open.Contribution{Modal: "x"}, true},
		{"undeclared tab", open.Contribution{IDETab: "x"}, true},
		{"undeclared sidebar", open.Contribution{Sidebar: "x"}, true},
		{"unknown mode", open.Contribution{NewThread: &open.NewThread{Mode: "clone"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := open.Check(targets, "k", &tt.opens)

			requireRejection(t, err, tt.bad)
		})
	}
}

func requireRejection(
	t *testing.T,
	err error,
	rejected bool,
) {
	t.Helper()
	if rejected {
		require.ErrorIs(t, err, check.ErrRejected)
		return
	}
	require.NoError(t, err)
}
