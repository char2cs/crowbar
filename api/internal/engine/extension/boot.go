package extension

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (e *Extension) Boot(
	ctx context.Context,
) (
	blamed []domain.ExtensionID,
	err error,
) {
	recovered := e.recoverUpdates(ctx)
	blamed, err = e.safemode.Boot(ctx)
	return blamed, errors.Join(recovered, err)
}
