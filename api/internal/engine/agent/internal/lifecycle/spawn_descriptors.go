package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type SpawnDescriptors interface {
	Get(
		ctx context.Context,
		providerID string,
	) (
		*descriptor.Descriptor,
		error,
	)
}
