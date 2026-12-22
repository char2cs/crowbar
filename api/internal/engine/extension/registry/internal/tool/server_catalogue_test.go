package tool_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

func definitionsOf(names ...string) (out []tool.Definition) {
	out = make([]tool.Definition, 0, len(names))
	for _, name := range names {
		out = append(out, tool.Definition{Name: name, ReadOnly: true})
	}
	return out
}

func TestCatalogueTools(t *testing.T) {
	catalogue := tool.NewCatalogue()
	assert.Empty(t, catalogue.Tools("git"))

	catalogue.Set("git", definitionsOf("a", "b"))
	assert.Equal(t, definitionsOf("a", "b"), catalogue.Tools("git"))

	catalogue.Set("git", definitionsOf("c"))
	assert.Equal(t, definitionsOf("c"), catalogue.Tools("git"))

	catalogue.Set("git", nil)
	assert.Empty(t, catalogue.Tools("git"))
}

func TestCatalogueToolsReturnsCopy(t *testing.T) {
	catalogue := tool.NewCatalogue()
	catalogue.Set("git", definitionsOf("a"))

	catalogue.Tools("git")[0].Name = "changed"

	assert.Equal(t, definitionsOf("a"), catalogue.Tools("git"))
}

func TestCatalogueDrop(t *testing.T) {
	catalogue := tool.NewCatalogue()
	catalogue.Set("git", definitionsOf("a"))
	catalogue.Set("lint", definitionsOf("b"))

	catalogue.Drop("git")

	assert.Empty(t, catalogue.Tools("git"))
	assert.Equal(t, definitionsOf("b"), catalogue.Tools("lint"))
}

func idsUpTo(count int) (ids []string) {
	ids = make([]string, 0, count)
	for index := range count {
		ids = append(ids, fmt.Sprintf("ext%d", index))
	}
	return ids
}

func catalogueWith(ids []string) interface {
	Hermes(installOrder []string) (selection tool.Selection)
} {
	catalogue := tool.NewCatalogue()
	for _, id := range ids {
		catalogue.Set(id, definitionsOf("x"))
	}
	return catalogue
}

func TestCatalogueHermes(t *testing.T) {
	tests := []struct {
		name     string
		withTool []string
		order    []string
		included []string
		left     []string
	}{
		{name: "nothing installed", order: nil},
		{
			name:     "extensions without tools are skipped",
			withTool: []string{"ext1"},
			order:    idsUpTo(3),
			included: []string{"ext1"},
		},
		{
			name:     "fifteen fit",
			withTool: idsUpTo(15),
			order:    idsUpTo(15),
			included: idsUpTo(15),
		},
		{
			name:     "the rest are left out in order",
			withTool: idsUpTo(18),
			order:    idsUpTo(18),
			included: idsUpTo(15),
			left:     []string{"ext15", "ext16", "ext17"},
		},
		{
			name:     "install order decides, not the id",
			withTool: []string{"a", "b"},
			order:    []string{"b", "a"},
			included: []string{"b", "a"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			catalogue := catalogueWith(tt.withTool)

			got := catalogue.Hermes(tt.order)

			assert.Equal(t, tt.included, got.Included)
			assert.Equal(t, tt.left, got.Left)
		})
	}
}
