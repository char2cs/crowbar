package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Pruner interface {
	Prune(
		ctx context.Context,
		owner extension.ID,
	) error
}
