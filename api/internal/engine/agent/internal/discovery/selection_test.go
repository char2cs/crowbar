package discovery_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
)

func TestModels_ListsACopyOfTheDeclaredCatalogue(t *testing.T) {
	d := loadDescriptor(t, "claude")
	d.Model.Available = []string{"sonnet", "opus"}

	got := discovery.Models(d)
	got[0] = "mutated"

	assert.Equal(t, []string{"sonnet", "opus"}, d.Model.Available)
	assert.Nil(t, discovery.Models(&descriptor.Descriptor{}))
	assert.Nil(t, discovery.Models(nil))
}

func TestModelParts(t *testing.T) {
	hermes := loadDescriptor(t, "hermes")
	cases := []struct {
		name string
		d    *descriptor.Descriptor
		id   string
		want map[string]string
	}{
		{"split on the separator", hermes, "alpha:m1", map[string]string{"provider": "alpha", "name": "m1"}},
		{"the tail keeps later separators", hermes, "alpha:a:b", map[string]string{"provider": "alpha", "name": "a:b"}},
		{"no separator", hermes, "plain", nil},
		{"no split declared", loadDescriptor(t, "claude"), "alpha:m1", nil},
		{"no descriptor", nil, "alpha:m1", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, discovery.ModelParts(tc.d, tc.id))
		})
	}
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
			assert.Equal(t, tc.want, discovery.Efforts(tc.d, tc.model))
		})
	}
}

func TestSteps(t *testing.T) {
	claude := loadDescriptor(t, "claude")
	cases := []struct {
		name string
		d    *descriptor.Descriptor
		sel  discovery.Selection
		want int
	}{
		{"nothing selected", claude, discovery.Selection{}, 0},
		{"model and effort", claude, discovery.Selection{Model: "m", Effort: "high"}, 2},
		{"all three", claude, discovery.Selection{Model: "m", Effort: "high", PermissionLevel: "trusted"}, 3},
		{"unknown permission level", claude, discovery.Selection{PermissionLevel: "nope"}, 0},
		{"no descriptor", nil, discovery.Selection{Model: "m"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Len(t, discovery.Steps(tc.d, tc.sel), tc.want)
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
		sel  discovery.Selection
		want int
	}{
		{"model only", d, discovery.Selection{Model: "m"}, 1},
		{"both", d, discovery.Selection{Model: "m", Effort: "e"}, 2},
		{"unselected", d, discovery.Selection{}, 0},
		{"no descriptor", nil, discovery.Selection{Model: "m"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Len(t, discovery.APISteps(tc.d, tc.sel), tc.want)
		})
	}
}

func TestRestartRequired(t *testing.T) {
	claude := loadDescriptor(t, "claude")
	idle := &descriptor.Descriptor{Model: &descriptor.ModelSpec{}}
	base := discovery.Selection{Model: "a", Effort: "low", PermissionLevel: "guarded"}
	cases := []struct {
		name    string
		d       *descriptor.Descriptor
		desired discovery.Selection
		want    bool
	}{
		{"unchanged", claude, base, false},
		{"model changed", claude, discovery.Selection{Model: "b", Effort: "low", PermissionLevel: "guarded"}, true},
		{"effort changed", claude, discovery.Selection{Model: "a", Effort: "high", PermissionLevel: "guarded"}, true},
		{"permission changed", claude, discovery.Selection{Model: "a", Effort: "low", PermissionLevel: "trusted"}, true},
		{"strategy is not restart", idle, discovery.Selection{Model: "b"}, false},
		{"no descriptor", nil, discovery.Selection{Model: "b"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, discovery.RestartRequired(tc.d, base, tc.desired))
		})
	}
}
