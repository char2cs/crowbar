package page_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestIDETabFrom(t *testing.T) {
	got := page.IDETabFrom(manifest.IDETab{ID: "t", Title: "T", Icon: "i", Entry: "t.html", When: []string{"any"}})

	assert.Equal(t, page.IDETab{ID: "t", Title: "T", Icon: "i", Entry: "t.html", When: []string{"any"}}, got)
}

func TestViewFrom(t *testing.T) {
	got := page.ViewFrom(manifest.View{ID: "v", Entry: "v.html", For: "thread"})

	assert.Equal(t, page.View{ID: "v", Entry: "v.html", For: "thread"}, got)
}

func TestSidebarFrom(t *testing.T) {
	got := page.SidebarFrom(manifest.Sidebar{ID: "s", Title: "S", Icon: "i", Entry: "s.html"})

	assert.Equal(t, page.Sidebar{ID: "s", Title: "S", Icon: "i", Entry: "s.html"}, got)
}
