package discovery_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
)

func TestDiscoveryEntry_AFreshDiscoveryKnowsNothing(t *testing.T) {
	prober := discovery.NewModelProber(newExecutor(t), realPaths{}, nil)
	d := discovery.New(prober, discovery.NewManifestFetch(newMemoryStore()))

	assert.Empty(t, d.Models("codex"))
	assert.Empty(t, d.Efforts("codex", ""))
	assert.Empty(t, d.DefaultModel("codex"))
	assert.Empty(t, d.DefaultEffort("codex", "m"))
	d.Close()
}
