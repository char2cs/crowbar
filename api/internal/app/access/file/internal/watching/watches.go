package watching

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/port"
)

type Watches interface {
	Issue(
		ctx context.Context,
		entry Watch,
	) error
	Close(
		key string,
	)
	Start(
		ctx context.Context,
		bus port.Bus,
	) error
}
