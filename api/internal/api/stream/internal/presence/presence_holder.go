package presence

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
)

type PresenceHolder interface {
	Hold(
		ctx context.Context,
		scope scope.Scope,
	) error
	Release(
		ctx context.Context,
		scope scope.Scope,
	)
}
