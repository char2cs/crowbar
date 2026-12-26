package input

import (
	"context"
)

type Paste interface {
	SetText(ctx context.Context, text string) error
	SetImage(ctx context.Context, path string) error
}
