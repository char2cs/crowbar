package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (e *Extension) Boot(
	ctx context.Context,
) (
	blamed []domain.ExtensionID,
	err error,
) {
	return e.safemode.Boot(ctx)
}
