package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Storage interface {
	Purge(
		ctx context.Context,
		id extension.ID,
	) error
}
