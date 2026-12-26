package input

import (
	"context"
)

type Menus interface {
	Activate(ctx context.Context, path []string) error
}
