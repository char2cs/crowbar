package input

import (
	"context"
)

type Drags interface {
	Drag(ctx context.Context, from string, to string) error
}
