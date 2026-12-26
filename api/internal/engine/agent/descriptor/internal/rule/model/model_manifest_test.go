package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/discover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
)

func TestModelManifest_AcceptsAWellFormedBlock(t *testing.T) {
	require.NoError(t, rule.Apply(withModelManifest(valid())))
}

func TestModelManifest_RejectsTheBrokenShapes(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{"no url", func(d *spec.Descriptor) { d.Model.Manifest.URL = "" }, "must be an https URL"},
		{"non-https url", func(d *spec.Descriptor) { d.Model.Manifest.URL = "http://example.com/m.json" }, "must be an https URL"},
		{"no items_path", func(d *spec.Descriptor) { d.Model.Manifest.ItemsPath = "" }, "items_path is required"},
		{"no item id", func(d *spec.Descriptor) { d.Model.Manifest.Item.ID = "" }, "requires id and label"},
		{"no item label", func(d *spec.Descriptor) { d.Model.Manifest.Item.Label = "" }, "requires id and label"},
		{
			"keep_when with no field",
			func(d *spec.Descriptor) { d.Model.Manifest.KeepWhen = &discover.ModelFieldMatch{Equals: "current"} },
			"keep_when.field is required",
		},
		{
			"timeout above the ceiling",
			func(d *spec.Descriptor) { d.Model.Manifest.TimeoutMS = modelspec.MaxModelManifestTimeoutMS + 1 },
			"timeout_ms must be between",
		},
		{
			"ttl above the ceiling",
			func(d *spec.Descriptor) { d.Model.Manifest.TTLMS = modelspec.MaxModelManifestTTLMS + 1 },
			"ttl_ms must be between",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withModelManifest(valid())
			tc.mutate(d)
			err := rule.Apply(d)
			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}
