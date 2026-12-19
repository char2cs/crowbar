package permission

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Grants interface {
	Grants(
		ctx context.Context,
		id extension.ID,
	) (
		grants []registry.Grant,
		err error,
	)
	Approve(
		ctx context.Context,
		grantID string,
		decision registry.Decision,
	) error
	Revoke(
		ctx context.Context,
		grantID string,
		decision registry.Decision,
	) error
}
