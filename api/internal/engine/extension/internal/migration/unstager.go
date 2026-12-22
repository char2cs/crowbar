package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Unstager interface {
	Unstage(
		ctx context.Context,
		id extension.ID,
	) error
}
