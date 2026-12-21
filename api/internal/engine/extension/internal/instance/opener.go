package instance

import (
	"context"
)

type Opener interface {
	Open(ctx context.Context) (Instance, error)
}
