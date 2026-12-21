package abandon_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
)

func TestSpawnAbandonAbandon(t *testing.T) {
	dirs := &abandon.FakeDirs{}
	injections := &abandon.FakeInjections{}
	surfaces := presence.NewSurfaces()
	surfaces.Set("r1", "chat")
	abandoner := abandon.NewSpawnAbandon(registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](), injections, surfaces, dirs)
	abandoner.Abandon(context.Background(), "r1", environment.Paths{Home: "h", TmpDir: "tmp"})
	require.Equal(t, []string{"r1"}, injections.Forgot)
	require.Equal(t, []string{"tmp"}, dirs.Reaped)
}
