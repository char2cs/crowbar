package tree

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Dispatcher interface {
	OnFileChange(
		ctx context.Context,
		evt domain.FileChangeEvent,
	)
}
