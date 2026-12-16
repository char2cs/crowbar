package variant

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type Link interface {
	Do(ctx context.Context, request binding.Request) (client.Response, error)
	ReadUntil(ctx context.Context, event string, deadline time.Time) (client.Frame, error)
	Read(ctx context.Context, deadline time.Time) (client.Frame, error)
	Reopen(ctx context.Context) error
}
