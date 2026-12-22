package open_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type testCheckCase struct {
	name    string
	targets open.Targets
	key     string
}

func TestCheck(t *testing.T) {
	tests := []testCheckCase{
		{"a declared modal", open.Targets{Modal: "m", OnClose: "a", When: "w"}, ""},
		{"a declared tab", open.Targets{IDETab: "t"}, ""},
		{"a declared sidebar", open.Targets{Sidebar: "s"}, ""},
		{"a new thread", open.Targets{NewThread: &open.NewThread{Mode: "import"}}, ""},
		{"no target", open.Targets{}, "k"},
		{"two targets", open.Targets{Modal: "m", IDETab: "t"}, "k"},
		{"modal fields without a modal", open.Targets{IDETab: "t", OnClose: "a"}, "k"},
		{"an undeclared modal", open.Targets{Modal: "x"}, "k.modal"},
		{"an undeclared tab", open.Targets{IDETab: "x"}, "k.ide-tab"},
		{"an undeclared sidebar", open.Targets{Sidebar: "x"}, "k.sidebar"},
		{"an unknown thread mode", open.Targets{NewThread: &open.NewThread{Mode: "x"}}, "k.new-thread.mode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckCase) run(
	t *testing.T,
) {
	pages := open.Pages{Modals: []string{"m"}, IDETabs: []string{"t"}, Sidebars: []string{"s"}}

	err := open.Check(pages, "k", &tt.targets)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, tt.key, bad.Key)
}
