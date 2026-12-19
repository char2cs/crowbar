package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type BootOpOwners interface {
	Standing(
		ctx context.Context,
		id extension.ID,
	) (
		BootOpStanding,
		error,
	)
}
