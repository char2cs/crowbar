package abandon_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/abandonfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/renderfix"
)

func TestSpawnAbandonAbandon(t *testing.T) {
	dirs := &renderfix.FakeDirs{}
	injections := &abandonfix.FakeInjections{}
	surfaces := presence.NewSurfaces()
	surfaces.Set("r1", "chat")
	abandon := abandon.NewSpawnAbandon(registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](), injections, surfaces, dirs)
	abandon.Abandon(context.Background(), "r1", spawnsite.SpawnPaths{Home: "h", TmpDir: "tmp"})
	require.Equal(t, []string{"r1"}, injections.Forgot)
	require.Equal(t, []string{"tmp"}, dirs.Reaped)
}
