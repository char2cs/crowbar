package toolset

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type Lister struct {
	registry Registry
}

func New(
	registry Registry,
) *Lister {
	return &Lister{registry: registry}
}

func (l *Lister) Names(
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
	for _, id := range limitFor(providerID, ids) {
		names = append(names, extensionServer(id))
	}
	return names, nil
}

func (l *Lister) Tools(
	ctx context.Context,
	providerID string,
	server string,
) (
	[]mcp.Tool,
	error,
) {
	if server == CoreServer {
		return coreTools(), nil
	}
	id, ok := extensionOf(server)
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
	return mcpTools(extensions[index].Tools), nil
}
