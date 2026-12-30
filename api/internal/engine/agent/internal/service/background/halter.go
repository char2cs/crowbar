package background

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Halter interface {
	HaltOwned(
		ctx context.Context,
		owner extension.ID,
	) error
}
