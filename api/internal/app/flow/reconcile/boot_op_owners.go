package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type BootOpOwners interface {
	Standing(
		ctx context.Context,
		id domain.ExtensionID,
	) (
		BootOpStanding,
		error,
	)
}
