package interopport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type InteropGrants interface {
	Check(
		ctx context.Context,
		extension extension.ID,
		capability registry.Capability,
	) error
}
