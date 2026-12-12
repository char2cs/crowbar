package reconcile

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type StoredRunner interface {
	Run(
		ctx context.Context,
		task domainfolder.Task,
	) error
}
