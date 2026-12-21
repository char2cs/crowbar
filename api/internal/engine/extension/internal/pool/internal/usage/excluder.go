package usage

import (
	"context"

	domaintrace "github.com/char2cs/crowbar/api/internal/domain/trace"
)

type Excluder interface {
	Exclusive(ctx context.Context, run func(ctx context.Context) error) (err error)
	FailCall(ctx context.Context, id domaintrace.ID, reason string) (err error)
}
