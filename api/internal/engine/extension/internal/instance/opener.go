package instance

import (
	"context"
)

type Opener interface {
	Open(ctx context.Context) (Instance, error)
	Close(ctx context.Context) error
}
