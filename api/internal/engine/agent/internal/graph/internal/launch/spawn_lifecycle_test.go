package launch_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	agentpermission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
)

type idleInjector struct{}

func (idleInjector) Inject(
	context.Context,
	mcpinject.Request,
) (
	mcpinject.Injection,
	error,
) {
	return mcpinject.Injection{}, nil
}

func (idleInjector) Unbind(
	string,
) {
}

func (idleInjector) Retire(
	string,
) []string {
	return nil
}

func (idleInjector) Release(
	string,
	string,
	string,
) error {
	return nil
}

func TestNewSpawnLifecycle_AMissingDependencyIsRefused(t *testing.T) {
	_, err := launch.NewSpawnLifecycle(
		environment.Config{}, nil, nil, nil, nil, nil, nil, nil, registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](), table.NewTable[runnerexit.Exit](), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, agentpermission.NewLevels(nil), mcpinject.Injector{Applier: idleInjector{}}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)

	require.Error(t, err)
}
