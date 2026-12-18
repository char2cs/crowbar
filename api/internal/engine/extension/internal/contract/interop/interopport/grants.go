package interopport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Grants interface {
	Check(
		ctx context.Context,
		extension domain.ExtensionID,
		capability registry.Capability,
	) error
}
