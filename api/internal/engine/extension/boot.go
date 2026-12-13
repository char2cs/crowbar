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
	identified := e.registry.IdentifyAll(ctx)
	recovered := e.recoverUpdates(ctx)
	blamed, err = e.safemode.Boot(ctx)
	if err == nil {
		e.keepBlame(blamed)
	}
	return blamed, errors.Join(identified, recovered, err)
}
