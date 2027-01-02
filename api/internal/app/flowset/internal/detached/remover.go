package detached

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
)

type Remover interface {
	Delete(
		ctx context.Context,
		space string,
	) error
	Run(
		ctx context.Context,
		task owned.Task,
	) error
}
