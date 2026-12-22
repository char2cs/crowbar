package standing

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type installedLister interface {
	Installed() []extension.ID
}

type declarationLookup interface {
	Lookup(
		id extension.ID,
	) (
		directory.Declaration,
		bool,
	)
}

type grantLister interface {
	List(
		ctx context.Context,
		id extension.ID,
	) (
		[]grant.Grant,
		error,
	)
}

type toolLister interface {
	Tools(
		id string,
	) []tool.Definition
}

type ToolServers interface {
	Extensions(
		ctx context.Context,
	) (
		servers []domaintool.Server,
		err error,
	)
}

type toolServers struct {
	installed    installedLister
	declarations declarationLookup
	grants       grantLister
	tools        toolLister
}

func NewToolServers(
	installed installedLister,
	declarations declarationLookup,
	grants grantLister,
	tools toolLister,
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
