package lookup_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
)

func TestSelectionCatalog_OffersTheDescriptorsModelsAndEfforts(t *testing.T) {
	catalog := lookup.NewSelectionCatalog()
	d := &descriptor.Descriptor{ID: "bare", Model: &descriptor.ModelSpec{Available: []string{"a", "b"}}}

	assert.Equal(t, []string{"a", "b"}, catalog.Models(d))
	assert.Empty(t, catalog.Efforts(d, "a"))
}
