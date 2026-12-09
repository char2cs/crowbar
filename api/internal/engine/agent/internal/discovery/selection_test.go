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
