package ownership

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type CoverGrants interface {
	Check(
		ctx context.Context,
		owner extension.ID,
		capability registry.Capability,
	) error
}
