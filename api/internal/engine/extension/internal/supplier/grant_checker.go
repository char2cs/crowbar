package supplier

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type GrantChecker interface {
	Check(
		ctx context.Context,
		owner extension.ID,
		capability registry.Capability,
	) error
}
