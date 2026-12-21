package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Reader interface {
	Of(
		ctx context.Context,
		id extension.ID,
	) (
		held Held,
		err error,
	)
}
