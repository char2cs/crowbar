package stream

import "context"

type PresenceHolder interface {
	Hold(
		ctx context.Context,
		scope Scope,
	) error
	Release(
		ctx context.Context,
		scope Scope,
	)
}
