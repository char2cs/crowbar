package alarm

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Upkeep interface {
	Run(ctx context.Context)
	ForgetOwner(
		ctx context.Context,
		owner extension.ID,
	) error
	ForgetSpace(
		ctx context.Context,
		spaceID string,
	) error
}
