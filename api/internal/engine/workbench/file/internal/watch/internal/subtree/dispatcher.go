package subtree

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
)

type Dispatcher interface {
	OnFileChange(
		ctx context.Context,
		evt filechange.Event,
	)
}
