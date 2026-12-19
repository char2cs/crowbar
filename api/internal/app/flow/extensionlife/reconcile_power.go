package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ReconcilePower interface {
	Disable(
		ctx context.Context,
		id extension.ID,
	) error
}
