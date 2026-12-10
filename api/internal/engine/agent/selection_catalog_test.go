package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestSelectionCatalog_OffersTheDescriptorsModelsAndEfforts(t *testing.T) {
	catalog := agent.NewSelectionCatalog()
	d := &descriptor.Descriptor{ID: "bare", Model: &descriptor.ModelSpec{Available: []string{"a", "b"}}}

	assert.Equal(t, []string{"a", "b"}, catalog.Models(d))
	assert.Empty(t, catalog.Efforts(d, "a"))
}
