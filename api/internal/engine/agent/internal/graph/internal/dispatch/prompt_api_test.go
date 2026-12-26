package dispatch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
)

func TestPromptAPI_ARunnerWithoutAConnectionIsNotConnectedAndRefusesPushes(t *testing.T) {
	api := dispatch.NewPromptAPI(registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]())

	err := api.Push(t.Context(), "r1", map[string]string{"text": "hi"})

	require.Error(t, err)
	assert.False(t, api.Connected("r1"))
}
