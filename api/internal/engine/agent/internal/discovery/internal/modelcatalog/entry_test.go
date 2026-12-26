package modelcatalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiscoveryEntry_AFreshDiscoveryKnowsNothing(t *testing.T) {
	d := newCatalog(nil)

	assert.Empty(t, d.Models("codex"))
	assert.Empty(t, d.Efforts("codex", ""))
	assert.Empty(t, d.DefaultModel("codex"))
	assert.Empty(t, d.DefaultEffort("codex", "m"))
	d.Close()
}
