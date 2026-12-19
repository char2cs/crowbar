package registry

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/tool"
)

type ToolServers struct {
	registry *Registry
}

func NewToolServers(
	registry *Registry,
) *ToolServers {
	return &ToolServers{registry: registry}
}

func (s *ToolServers) Extensions(
	ctx context.Context,
) (
	servers []tool.Server,
	err error,
) {
	for _, id := range s.registry.Installed() {
		grants, listErr := s.registry.grants.List(ctx, id)
		if listErr != nil {
			return nil, fmt.Errorf("registry: tool server %s: %w", id, listErr)
		}
		held, _ := s.registry.lookup(id)
		servers = append(servers, tool.Server{
			ID:      id.String(),
			Enabled: held.available,
			Granted: allApproved(grants),
			Tools:   toolsOf(s.registry.Tools(id)),
		})
	}
	return servers, nil
}

func toolsOf(
	definitions []ToolDefinition,
) (
	tools []tool.Tool,
) {
	for _, definition := range definitions {
		tools = append(tools, tool.Tool{
			Name:        definition.Name,
			Description: definition.Description,
			InputSchema: definition.Schema,
		})
	}
	return tools
}
