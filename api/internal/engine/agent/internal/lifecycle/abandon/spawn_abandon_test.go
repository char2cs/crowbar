package abandon_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/abandonfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/renderfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestSpawnAbandonAbandon(t *testing.T) {
	dirs := &renderfix.FakeDirs{}
	injections := &abandonfix.FakeInjections{}
	surfaces := presence.NewSurfaces()
	surfaces.Set("r1", "chat")
	abandon := abandon.NewSpawnAbandon(link.NewConns[protocol.Conn, *spawn.AliasDescriptor](), injections, surfaces, dirs)
	abandon.Abandon(context.Background(), "r1", render.SpawnPaths{Home: "h", TmpDir: "tmp"})
	require.Equal(t, []string{"r1"}, injections.Forgot)
	require.Equal(t, []string{"tmp"}, dirs.Reaped)
}
