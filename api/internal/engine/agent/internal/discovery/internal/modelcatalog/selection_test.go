package modelcatalog_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog"

	"github.com/stretchr/testify/assert"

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
