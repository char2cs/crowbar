package page_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/page"
)

type testCheckCase struct {
	name     string
	tabs     []page.IDETab
	views    []page.View
	sidebars []page.Sidebar
	bad      bool
}

func TestCheck(t *testing.T) {
	tab := page.IDETab{ID: "t", Title: "T", Icon: "i", Entry: "t.html", When: []string{"any"}}
	view := page.View{ID: "v", Entry: "v.html", For: "folder"}
	sidebar := page.Sidebar{ID: "s", Title: "S", Icon: "i", Entry: "s.html"}
	tests := []testCheckCase{
		{"valid", []page.IDETab{tab}, []page.View{view}, []page.Sidebar{sidebar}, false},
		{"nothing", nil, nil, nil, false},
		{"tab without a title", []page.IDETab{{ID: "t", Icon: "i", Entry: "t.html", When: []string{"any"}}}, nil, nil, true},
		{"tab with a bad when", []page.IDETab{{ID: "t", Title: "T", Icon: "i", Entry: "t.html", When: []string{"never"}}}, nil, nil, true},
		{"repeated tab", []page.IDETab{tab, tab}, nil, nil, true},
		{"view with a bad for", nil, []page.View{{ID: "v", Entry: "v.html", For: "space"}}, nil, true},
		{"two thread views", nil, []page.View{{ID: "a", Entry: "a.html", For: "thread"}, {ID: "b", Entry: "b.html", For: "thread"}}, nil, true},
		{"sidebar without an icon", nil, nil, []page.Sidebar{{ID: "s", Title: "S", Entry: "s.html"}}, true},
		{"repeated sidebar", nil, nil, []page.Sidebar{sidebar, sidebar}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckCase) run(
	t *testing.T,
) {
	err := page.Check(tt.tabs, tt.views, tt.sidebars)

	if tt.bad {
		require.ErrorIs(t, err, check.ErrRejected)
		return
	}
	require.NoError(t, err)
}
