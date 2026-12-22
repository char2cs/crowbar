package toolset

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset/internal/builtin"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset/internal/endpoint"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type toolLister struct {
	registry Registry
}

func New(
	registry Registry,
) Lister {
	return &toolLister{registry: registry}
}

func (l *toolLister) Names(
	ctx context.Context,
	_ string,
	providerID string,
) (
	names []string,
	err error,
) {
	extensions, err := l.registry.Extensions(ctx)
	if err != nil {
		return nil, fmt.Errorf("toolset: names: %w", err)
	}
	var ids []string
	for _, extension := range extensions {
		if served(extension) {
			ids = append(ids, extension.ID)
		}
	}
	names = []string{CoreServer}
	for _, id := range endpoint.Limit(providerID, ids) {
		names = append(names, endpoint.ExtensionServer(id))
	}
	return names, nil
}

func (l *toolLister) Tools(
	ctx context.Context,
	providerID string,
	server string,
) (
	[]mcp.Tool,
	error,
) {
	if server == CoreServer {
		return builtin.Tools(), nil
	}
	id, ok := endpoint.ExtensionOf(server)
	if !ok {
		return nil, fmt.Errorf("toolset: tools: %q: %w", server, ErrUnknownServer)
	}
	extensions, err := l.registry.Extensions(ctx)
	if err != nil {
		return nil, fmt.Errorf("toolset: tools: %w", err)
	}
	index := slices.IndexFunc(extensions, func(extension Extension) bool {
		return extension.ID == id
	})
	if index < 0 || !served(extensions[index]) {
		return nil, nil
	}
	return endpoint.MCPTools(extensions[index].Tools), nil
}
