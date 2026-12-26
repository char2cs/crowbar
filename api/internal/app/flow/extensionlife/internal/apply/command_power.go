package apply

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type CommandPower interface {
	Enable(
		ctx context.Context,
		id extension.ID,
		decision registry.Decision,
	) error
	Disable(
		ctx context.Context,
		id extension.ID,
	) error
	Restart(
		id extension.ID,
	)
}
