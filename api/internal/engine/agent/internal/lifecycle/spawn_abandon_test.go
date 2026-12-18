package lifecycle_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/surface"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type fakeInjections struct {
	recorded map[string][]string
	forgot   []string
}

func (i *fakeInjections) Record(
	runnerID string,
	documents ...string,
) {
	if i.recorded == nil {
		i.recorded = map[string][]string{}
	}
	i.recorded[runnerID] = append(i.recorded[runnerID], documents...)
}

func (i *fakeInjections) Forget(
	runnerID string,
) {
	i.forgot = append(i.forgot, runnerID)
}

func TestSpawnAbandonAbandon(t *testing.T) {
	dirs := &fakeDirs{}
	injections := &fakeInjections{}
	surfaces := surface.NewSurfaces()
	surfaces.Set("r1", "chat")
	abandon := lifecycle.NewSpawnAbandon(conn.NewConns[*protocol.APIConn, *spawn.AliasDescriptor](), injections, surfaces, dirs)
	abandon.Abandon(context.Background(), "r1", lifecycle.SpawnPaths{Home: "h", TmpDir: "tmp"})
	require.Equal(t, []string{"r1"}, injections.forgot)
	require.Equal(t, []string{"tmp"}, dirs.reaped)
}
