package inventory

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type grantedToolServers struct {
	registrations registrations
}

func NewToolServers(
	held registrations,
) ToolServers {
	return &grantedToolServers{registrations: held}
}

func (s *grantedToolServers) Extensions(
	ctx context.Context,
) (
	servers []domaintool.Server,
	err error,
) {
	for _, id := range s.registrations.Installed() {
		grants, listErr := s.registrations.ListGrants(ctx, id)
		if listErr != nil {
			return nil, fmt.Errorf("registry: tool server %s: %w", id, listErr)
		}
		held, _ := s.registrations.Lookup(id)
		servers = append(servers, domaintool.Server{
			ID:      id.String(),
			Enabled: held.Available,
			Granted: grant.IsApproved(grants, grant.MCP),
			Tools:   toolsOf(s.registrations.Tools(id)),
		})
	}
	selectHermes(servers)
	return servers, nil
}

func (s *grantedToolServers) LeftOut(
	ctx context.Context,
	id extension.ID,
) (
	left bool,
	err error,
) {
	servers, err := s.Extensions(ctx)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(servers, func(held domaintool.Server) bool {
		return held.ID == id.String() && eligible(held) && !held.Hermes
	}), nil
}

func toolsOf(
	definitions []tool.Definition,
) (
	tools []domaintool.Tool,
) {
	for _, definition := range definitions {
		tools = append(tools, domaintool.Tool{
			Name:        definition.Name,
			Description: definition.Description,
			InputSchema: definition.Schema,
		})
	}
	return tools
}
