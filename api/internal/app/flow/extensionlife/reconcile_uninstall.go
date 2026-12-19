package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ReconcileUninstall interface {
	Uninstall(
		ctx context.Context,
		id extension.ID,
	) error
}
