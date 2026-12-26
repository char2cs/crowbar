package tool_test

import (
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
