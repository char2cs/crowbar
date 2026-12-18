package modelcatalog_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/manifestfetch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"

	"github.com/stretchr/testify/assert"
)

func TestDiscoveryEntry_AFreshDiscoveryKnowsNothing(t *testing.T) {
	prober := modelprobe.NewModelProber(newExecutor(t), realPaths(), nil)
	d := modelcatalog.New(prober, manifestfetch.NewManifestFetch(newMemoryStore()))

	assert.Empty(t, d.Models("codex"))
	assert.Empty(t, d.Efforts("codex", ""))
	assert.Empty(t, d.DefaultModel("codex"))
	assert.Empty(t, d.DefaultEffort("codex", "m"))
	d.Close()
}
