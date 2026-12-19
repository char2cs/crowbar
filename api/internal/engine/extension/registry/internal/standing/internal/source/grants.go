package source

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

type Grants interface {
	List(
		ctx context.Context,
		id domain.ExtensionID,
	) (
		[]grant.Grant,
		error,
	)
}
