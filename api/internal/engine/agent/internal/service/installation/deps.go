package installation

import (
	"context"

	providers "github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

type Deps struct {
	Gate    providers.Descriptors
	Choices interface {
		Forget(ctx context.Context, id string) error
	}
	Models interface {
		Forget(id string) error
	}
	Runners interface {
		AwaitUnused(ctx context.Context, providerID string) (used bool, err error)
	}
}
