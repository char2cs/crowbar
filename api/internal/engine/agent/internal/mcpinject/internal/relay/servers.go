package relay

import "context"

type Servers interface {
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
	Unbind(
		relayID string,
	)
}
