package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestPages(t *testing.T) {
	got, _ := read(t, edit{old: views, replacement: "views:    [{ id: board, entry: ui/index.html#board, for: folder }]"})
	declared := got.Entry.Contributions

	assert.Equal(t, []contribution.IDETab{{
		ID: "review", Title: "Branch review", Icon: "git-pull-request", Entry: "ui/index.html#review", When: "thread",
	}}, declared.IDETabs)
	assert.Equal(t, []contribution.Sidebar{{
		ID: "changes", Title: "Changes", Icon: "git-diff", Entry: "ui/index.html#changes",
	}}, declared.Sidebars)
	assert.Equal(t, []contribution.View{{ID: "board", Entry: "ui/index.html#board", For: "folder"}}, declared.Views)
}
