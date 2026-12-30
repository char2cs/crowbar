package alarm

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
)

type Kept interface {
	courier.Keeper
	Spaces(
		ctx context.Context,
		id extension.ID,
	) (
		spaces []string,
		err error,
	)
}
