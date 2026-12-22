package transport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Session interface {
	Sub(
		ctx context.Context,
		req wire.Request,
	)
	Unsub(
		scope string,
	)
	Close()
}
