package conform

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type RuntimeFactory interface {
	Runtime(
		ctx context.Context,
		descriptor *spec.Descriptor,
	) (Runtime, error)
}
