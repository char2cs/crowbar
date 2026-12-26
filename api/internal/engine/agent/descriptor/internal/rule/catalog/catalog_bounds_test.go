package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
)

func TestCatalogBounds_RejectsAnUnknownCompletenessOrAValueOverItsCeiling(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"unknown completeness",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Completeness = "probably" },
			"unsupported completeness",
		},
		{
			"timeout above the ceiling",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.TimeoutMS = catalog.MaxCatalogTimeoutMS + 1 },
			"timeout_ms must be between",
		},
		{
			"negative item cap",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.MaxItems = -1 },
			"max_items must be between",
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
