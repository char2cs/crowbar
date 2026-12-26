package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestCatalogItemMapping_RejectsAnIncompleteOrUnknownTemplate(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"no label",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Item.Label = "" },
			"requires label and insert_text",
		},
		{
			"no insert text",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Item.InsertText = "" },
			"requires label and insert_text",
		},
		{
			"an unknown placeholder",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Item.Label = "{unknown}" },
			"unsupported template",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withCatalog(valid())
			tc.mutate(d)

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}
