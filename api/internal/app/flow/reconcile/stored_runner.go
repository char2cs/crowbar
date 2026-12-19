package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
)

type StoredRunner interface {
	Run(
		ctx context.Context,
		task owned.Task,
	) error
}
