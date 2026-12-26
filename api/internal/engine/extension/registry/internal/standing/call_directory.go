package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type CallDirectory interface {
	Standing(
		ctx context.Context,
		id extension.ID,
	) (
		extension.ExtcallStanding,
		error,
	)
}
