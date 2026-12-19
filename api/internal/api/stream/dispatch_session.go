package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type DispatchSession interface {
	Sub(
		ctx context.Context,
		req wire.Request,
	)
	Unsub(
		scope string,
	)
	Close()
}
