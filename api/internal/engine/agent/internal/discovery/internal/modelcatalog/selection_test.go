package modelcatalog_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestModels_ListsACopyOfTheDeclaredCatalogue(t *testing.T) {
	d := loadDescriptor(t, "claude")
	d.Model.Available = []string{"sonnet", "opus"}

	got := modelcatalog.Models(d)
	got[0] = "mutated"

	assert.Equal(t, []string{"sonnet", "opus"}, d.Model.Available)
	assert.Nil(t, modelcatalog.Models(&descriptor.Descriptor{}))
	assert.Nil(t, modelcatalog.Models(nil))
}

func loadDescriptor(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), id, nil)
	require.NoError(t, err)
	return d
}

func TestEfforts(t *testing.T) {
	d := &descriptor.Descriptor{Effort: &descriptor.EffortSpec{Available: map[string][]string{
		"m1":                         {"low", "high"},
		descriptor.EffortFallbackKey: {"medium"},
	}}}
	cases := []struct {
		name  string
		d     *descriptor.Descriptor
		model string
		want  []string
	}{
		{"declared model", d, "m1", []string{"low", "high"}},
		{"fallback for unknown model", d, "other", []string{"medium"}},
		{"no effort declared", &descriptor.Descriptor{}, "m1", nil},
		{"no descriptor", nil, "m1", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, modelcatalog.Efforts(tc.d, tc.model))
		})
	}
}

func TestSteps(t *testing.T) {
	claude := loadDescriptor(t, "claude")
	cases := []struct {
		name string
		d    *descriptor.Descriptor
		sel  modelcatalog.Selection
		want int
	}{
		{"nothing selected", claude, modelcatalog.Selection{}, 0},
		{"model and effort", claude, modelcatalog.Selection{Model: "m", Effort: "high"}, 2},
		{"all three", claude, modelcatalog.Selection{Model: "m", Effort: "high", PermissionLevel: "trusted"}, 3},
		{"unknown permission level", claude, modelcatalog.Selection{PermissionLevel: "nope"}, 0},
		{"no descriptor", nil, modelcatalog.Selection{Model: "m"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Len(t, modelcatalog.Steps(tc.d, tc.sel), tc.want)
		})
	}
}

func TestAPISteps(t *testing.T) {
	d := &descriptor.Descriptor{
		Model:  &descriptor.ModelSpec{APIApply: descriptor.InjectSteps{{Verb: "set_model"}}},
		Effort: &descriptor.EffortSpec{APIApply: descriptor.InjectSteps{{Verb: "set_effort"}}},
	}
	cases := []struct {
		name string
		d    *descriptor.Descriptor
		sel  modelcatalog.Selection
		want int
	}{
		{"model only", d, modelcatalog.Selection{Model: "m"}, 1},
		{"both", d, modelcatalog.Selection{Model: "m", Effort: "e"}, 2},
		{"unselected", d, modelcatalog.Selection{}, 0},
		{"no descriptor", nil, modelcatalog.Selection{Model: "m"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Len(t, modelcatalog.APISteps(tc.d, tc.sel), tc.want)
		})
	}
}

func TestRestartRequired(t *testing.T) {
	claude := loadDescriptor(t, "claude")
	idle := &descriptor.Descriptor{Model: &descriptor.ModelSpec{}}
	base := modelcatalog.Selection{Model: "a", Effort: "low", PermissionLevel: "guarded"}
	cases := []struct {
		name    string
		d       *descriptor.Descriptor
		desired modelcatalog.Selection
		want    bool
	}{
		{"unchanged", claude, base, false},
		{"model changed", claude, modelcatalog.Selection{Model: "b", Effort: "low", PermissionLevel: "guarded"}, true},
		{"effort changed", claude, modelcatalog.Selection{Model: "a", Effort: "high", PermissionLevel: "guarded"}, true},
		{"permission changed", claude, modelcatalog.Selection{Model: "a", Effort: "low", PermissionLevel: "trusted"}, true},
		{"strategy is not restart", idle, modelcatalog.Selection{Model: "b"}, false},
		{"no descriptor", nil, modelcatalog.Selection{Model: "b"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, modelcatalog.RestartRequired(tc.d, base, tc.desired))
		})
	}
}
