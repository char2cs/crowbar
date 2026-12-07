package fault

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type EventSource interface {
	ReadUntil(ctx context.Context, event string, deadline time.Time) (client.Frame, error)
}
