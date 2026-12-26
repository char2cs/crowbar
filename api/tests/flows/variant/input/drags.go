package input

import (
	"context"
)

type Drags interface {
	Drag(ctx context.Context, from, to string) error
}
