package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestArgv_RejectsEmptyEntriesForbiddenFlagsAndMisplacedIDSlots(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"an empty argv entry",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Command = []string{"debug", ""} },
			"must be fixed non-empty argv",
		},
		{
			"a forbidden flag in a discovery command",
			func(d *spec.Descriptor) {
				d.Spawn.ForbidFlags = []string{"debug"}
			},
			"forbidden flag",
		},
		{
			"a detail command with no id slot",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Pipeline = inventoryPipeline([]string{"plugin", "details"})
			},
			"exactly once",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withCatalog(valid())
			tc.mutate(d)

			err := rule.Apply(d)

			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func inventoryPipeline(detailCommand []string) spec.CatalogPipelineSpec {
	return spec.CatalogPipelineSpec{
		Adapter:          spec.CatalogAdapterJSONInventoryDetails,
		Command:          []string{"plugin", "list"},
		RowsPath:         "[]",
		EnabledField:     "enabled",
		IDField:          "id",
		DetailCommand:    detailCommand,
		DetailPattern:    `(?P<items>x)`,
		DetailItemsGroup: "items",
		DetailSeparator:  ",",
		Item:             spec.CatalogItemMapping{Label: "{name}", InsertText: "/{name} "},
	}
}
