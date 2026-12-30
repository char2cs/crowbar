package announce

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
)

type Started interface {
	courier.Keeper
	Announce(
		ctx context.Context,
		id extension.ID,
	) error
}
