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

func TestViewFromKeepsHowThePageIsPlaced(t *testing.T) {
	share := 60

	got := page.ViewFrom(manifest.View{ID: "v", Entry: "v.html", For: "folder", PageShare: &share, Narrow: "below"})

	assert.Equal(t, page.View{ID: "v", Entry: "v.html", For: "folder", PageShare: 60, Narrow: "below"}, got)
}

func TestIDETabFromKeepsAFixedTab(t *testing.T) {
	got := page.IDETabFrom(manifest.IDETab{ID: "t", When: manifest.Visibility{"own-thread"}, Fixed: true, Narrow: "below"})

	assert.Equal(t, page.IDETab{ID: "t", When: []string{"own-thread"}, Fixed: true, Narrow: "below"}, got)
}
