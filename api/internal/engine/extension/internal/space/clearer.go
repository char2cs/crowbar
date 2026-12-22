package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Clearer interface {
	Clear(
		ctx context.Context,
		owner extension.ID,
	) error
}
