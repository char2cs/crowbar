package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Switcher interface {
	Enable(
		ctx context.Context,
		id extension.ID,
	) error
	Disable(
		ctx context.Context,
		id extension.ID,
	) error
	Restart(
		id extension.ID,
	)
}
