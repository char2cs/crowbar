package render

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

const CoreServer = "crw"

func ServerNames(
	ctx context.Context,
	servers env.Servers,
	mcpEnabled func(ctx context.Context, providerID string) (bool, error),
	runnerID string,
	providerID string,
) (
	names []string,
	err error,
) {
	enabled, err := mcpEnabled(ctx, providerID)
	if err != nil {
		return nil, fmt.Errorf("mcpinject: tools switch: %w", err)
	}
	if !enabled {
		return nil, nil
	}
	extensions, err := servers.Names(ctx, runnerID, providerID)
	if err != nil {
		return nil, fmt.Errorf("mcpinject: server names: %w", err)
	}
	extensions = slices.DeleteFunc(slices.Clone(extensions), func(name string) bool {
		return name == CoreServer
	})
	return append([]string{CoreServer}, extensions...), nil
}
