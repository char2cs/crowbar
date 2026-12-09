package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type Descriptors interface {
	Get(
		ctx context.Context,
		providerID string,
	) (
		*mapping.AliasDescriptor,
		error,
	)
}
