package standing

import (
	"context"
	"fmt"

	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/source"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type ToolServers interface {
	Extensions(
		ctx context.Context,
	) (
		servers []domaintool.Server,
		err error,
	)
}

type toolServers struct {
	installed    source.Installed
	declarations source.Declarations
	grants       source.Grants
	tools        source.Tools
}

func NewToolServers(
	installed source.Installed,
	declarations source.Declarations,
	grants source.Grants,
	tools source.Tools,
) ToolServers {
	return &toolServers{installed: installed, declarations: declarations, grants: grants, tools: tools}
}

func (s *toolServers) Extensions(
	ctx context.Context,
) (
	servers []domaintool.Server,
	err error,
) {
	for _, id := range s.installed.Installed() {
		grants, listErr := s.grants.List(ctx, id)
		if listErr != nil {
			return nil, fmt.Errorf("registry: tool server %s: %w", id, listErr)
		}
		held, _ := s.declarations.Lookup(id)
		servers = append(servers, domaintool.Server{
			ID:      id.String(),
			Enabled: held.Available,
			Granted: grant.AllApproved(grants),
			Tools:   toolsOf(s.tools.Tools(id.String())),
		})
	}
	return servers, nil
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
