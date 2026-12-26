package extcall

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Directory interface {
	Standing(
		ctx context.Context,
		id extension.ID,
	) (
		Standing,
		error,
	)
}
