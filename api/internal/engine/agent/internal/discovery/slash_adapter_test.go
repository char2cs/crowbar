package discovery_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"
)

func TestSlashAdapter_Probe_TheTextSectionAdapterReadsTheMarkedBlock(t *testing.T) {
	got, err := slashProbe(t, descriptorWith(textSectionSpec()), textSectionReply(t, "- alpha: one"))

	require.NoError(t, err)
	assert.Equal(t, []string{"alpha"}, labelsOfKind(got, slash.CatalogItemKindSkill))
}

func TestSlashAdapter_Probe_TheInventoryAdapterListsTheEnabledRows(t *testing.T) {
	exec := &scriptedExecutor{replies: map[string]string{
		"plugin list --json": oneEnabledPlugin,
		"plugin details a@x": claudeSuperpowersDetails,
	}}

	got, err := slashProbe(t, descriptorWith(inventorySpec()), exec)

	require.NoError(t, err)
	assert.Equal(t, []string{"a:brainstorming", "a:systematic-debugging", "a:writing-plans"},
		labelsOfKind(got, slash.CatalogItemKindSkill))
}

func TestSlashAdapter_Probe_AnUnknownAdapterIsMalformed(t *testing.T) {
	spec := textSectionSpec()
	spec.Pipeline.Adapter = "unknown"

	_, err := slashProbe(t, descriptorWith(spec), &scriptedExecutor{})

	assert.ErrorIs(t, err, discovery.ErrCatalogMalformedOutput)
}
