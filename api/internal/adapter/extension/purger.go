package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type purger interface {
	Purge(
		ctx context.Context,
		owner extension.ID,
	) error
}
