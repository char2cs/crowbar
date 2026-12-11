package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ReconcileUninstall interface {
	Uninstall(
		ctx context.Context,
		id domain.ExtensionID,
	) error
}
