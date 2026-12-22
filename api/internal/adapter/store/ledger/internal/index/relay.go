package index

import "context"

type Relay interface {
	RelayOwner(
		ctx context.Context,
		relayID string,
	) (
		string,
		bool,
		error,
	)
}
