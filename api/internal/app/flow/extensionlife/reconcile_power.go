package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ReconcilePower interface {
	Disable(
		ctx context.Context,
		id domain.ExtensionID,
	) error
}
