package storm

import (
	"context"
)

type Host interface {
	Kill(ctx context.Context) error
}
