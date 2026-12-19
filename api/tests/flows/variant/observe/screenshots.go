package observe

import (
	"context"
)

type Screenshots interface {
	Screenshot(ctx context.Context) ([]byte, error)
}
