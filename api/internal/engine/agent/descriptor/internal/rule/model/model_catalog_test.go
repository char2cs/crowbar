package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
)

func TestSelection_AcceptsAnEmptyModelCatalogue(t *testing.T) {
	d := withSelection(valid())
	d.Model.Available = nil

	require.NoError(t, rule.Apply(d))
}

func TestModelCatalog_RejectsEveryPairOfSources(t *testing.T) {
	testCases := []struct {
		name   string
		mutate func(*spec.Descriptor)
	}{
		{"available + discover", func(d *spec.Descriptor) {
			d.Model = withModelDiscover(&spec.Descriptor{}).Model
			d.Model.Available = []string{"a"}
		}},
		{"available + manifest", func(d *spec.Descriptor) {
			d.Model = withModelManifest(&spec.Descriptor{}).Model
			d.Model.Available = []string{"a"}
		}},
		{"discover + manifest", func(d *spec.Descriptor) {
			d.Model = withModelDiscover(&spec.Descriptor{}).Model
			d.Model.Manifest = withModelManifest(&spec.Descriptor{}).Model.Manifest
		}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			tc.mutate(d)

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), "mutually exclusive")
		})
	}
}

func TestModelCatalog_RejectsABrokenIDSplit(t *testing.T) {
	for name, split := range map[string]*modelspec.IDSplit{
		"no separator": {Names: []string{"a", "b"}},
		"one name":     {Sep: ":", Names: []string{"a"}},
		"repeated":     {Sep: ":", Names: []string{"a", "a"}},
	} {
		t.Run(name, func(t *testing.T) {
			d := withAPIDiscover()
			d.Model.IDSplit = split
			err := rule.Apply(d)
			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), "model.id_split")
		})
	}
	d := withAPIDiscover()
	d.Model.IDSplit = &modelspec.IDSplit{Sep: ":", Names: []string{"a", "b"}}
	require.NoError(t, rule.Apply(d))
}
