package relay

import "context"

type Relay interface {
	Start(
		ctx context.Context,
	) error
}
