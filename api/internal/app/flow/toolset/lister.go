package toolset

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type Lister struct {
	registry  Registry
	providers ProviderTools
}

func New(
	registry Registry,
	providers ProviderTools,
) *Lister {
	return &Lister{registry: registry, providers: providers}
}

func (l *Lister) Names(
	ctx context.Context,
	_ string,
	providerID string,
) (
	names []string,
	err error,
) {
	on, err := l.switchedOn(ctx, providerID)
	if err != nil || !on {
		return nil, err
	}
	extensions, err := l.registry.Extensions(ctx)
	if err != nil {
		return nil, fmt.Errorf("toolset: names: %w", err)
	}
	var ids []string
	for _, extension := range extensions {
		if extension.served() {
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
	on, err := l.switchedOn(ctx, providerID)
	if err != nil {
		return nil, err
	}
	if !on {
		return nil, ErrToolsDisabled
	}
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
	if index < 0 || !extensions[index].served() {
		return nil, nil
	}
	return slices.Clone(extensions[index].Tools), nil
}

func (l *Lister) switchedOn(
	ctx context.Context,
	providerID string,
) (
	bool,
	error,
) {
	on, err := l.providers.ToolsOn(ctx, providerID)
	if err != nil {
		return false, fmt.Errorf("toolset: tools switch: %w", err)
	}
	return on, nil
}
