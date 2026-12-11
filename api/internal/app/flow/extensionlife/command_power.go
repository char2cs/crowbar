package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CommandPower interface {
	Enable(
		ctx context.Context,
		id domain.ExtensionID,
	) error
	Disable(
		ctx context.Context,
		id domain.ExtensionID,
	) error
	Restart(
		id domain.ExtensionID,
	)
}
