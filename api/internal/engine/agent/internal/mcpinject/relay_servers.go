package mcpinject

import "context"

type RelayServers interface {
	Servers(
		ctx context.Context,
		relayID string,
	) (
		[]string,
		error,
	)
	Bind(
		ctx context.Context,
		relayID string,
		names []string,
	) error
}
