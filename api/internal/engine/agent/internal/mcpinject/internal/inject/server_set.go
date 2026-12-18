package inject

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/server"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const coreServer = "crw"

type serverSet struct {
	servers port.Servers
	tools   server.ToolSwitch
}

func (s serverSet) names(
	ctx context.Context,
	runnerID string,
	providerID string,
) (
	names []string,
	err error,
) {
	enabled, err := s.tools.MCPEnabled(ctx, providerID)
	if err != nil {
		return nil, fmt.Errorf("mcpinject: tools switch: %w", err)
	}
	if !enabled {
		return nil, nil
	}
	extensions, err := s.servers.Names(ctx, runnerID, providerID)
	if err != nil {
		return nil, fmt.Errorf("mcpinject: server names: %w", err)
	}
	extensions = slices.DeleteFunc(slices.Clone(extensions), func(name string) bool {
		return name == coreServer
	})
	return append([]string{coreServer}, extensions...), nil
}
