package survey

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type BootOpOwners interface {
	Standing(
		ctx context.Context,
		id extension.ID,
	) (
		extension.BootOpStanding,
		error,
	)
}
