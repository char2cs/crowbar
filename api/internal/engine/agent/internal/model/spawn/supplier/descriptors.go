package supplier

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Descriptors interface {
	Get(
		ctx context.Context,
		providerID string,
	) (
		*descriptor.Descriptor,
		error,
	)
}
