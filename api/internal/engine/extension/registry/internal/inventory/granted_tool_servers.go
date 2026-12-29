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
	return servers, nil
}

func (s *grantedToolServers) LeftOut(
	ctx context.Context,
	id extension.ID,
	limits []domaintool.Limits,
) (
	by []domaintool.Limits,
	err error,
) {
	servers, err := s.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	place := slices.IndexFunc(slices.DeleteFunc(servers, ineligible), func(held domaintool.Server) bool {
		return held.ID == id.String()
	})
	for _, limit := range limits {
		if limit.LeavesOut(place) {
			by = append(by, limit)
		}
	}
	return by, nil
}

func ineligible(
	server domaintool.Server,
) bool {
	return !server.Enabled || !server.Granted || len(server.Tools) == 0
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
