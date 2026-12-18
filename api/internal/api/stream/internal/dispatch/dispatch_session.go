package dispatch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type DispatchSession interface {
	Sub(
		ctx context.Context,
		req event.Request,
	)
	Unsub(
		scope string,
	)
	Close()
}
