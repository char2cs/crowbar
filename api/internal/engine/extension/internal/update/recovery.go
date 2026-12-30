package update

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Recovery interface {
	Recover(
		ctx context.Context,
		blamed []extension.ID,
	) error
}
