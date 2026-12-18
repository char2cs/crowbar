package standing

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type Installed interface {
	Installed() []domain.ExtensionID
}

type Tools interface {
	Tools(
		id string,
	) []tool.Definition
}

type ToolServers struct {
	installed    Installed
	declarations Declarations
	grants       Grants
	tools        Tools
}

func NewToolServers(
	installed Installed,
	declarations Declarations,
	grants Grants,
	tools Tools,
) *ToolServers {
	return &ToolServers{installed: installed, declarations: declarations, grants: grants, tools: tools}
}

func (s *ToolServers) Extensions(
	ctx context.Context,
) (
	servers []domain.ToolServer,
	err error,
) {
	for _, id := range s.installed.Installed() {
		grants, listErr := s.grants.List(ctx, id)
		if listErr != nil {
			return nil, fmt.Errorf("registry: tool server %s: %w", id, listErr)
		}
		held, _ := s.declarations.Lookup(id)
		servers = append(servers, domain.ToolServer{
			ID:      id.String(),
			Enabled: held.Available,
			Granted: allApproved(grants),
			Tools:   toolsOf(s.tools.Tools(id.String())),
		})
	}
	return servers, nil
}

func toolsOf(
	definitions []tool.Definition,
) (
	tools []domain.Tool,
) {
	for _, definition := range definitions {
		tools = append(tools, domain.Tool{
			Name:        definition.Name,
			Description: definition.Description,
			InputSchema: definition.Schema,
		})
	}
	return tools
}
