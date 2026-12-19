package input

import (
	"context"
)

type Keys interface {
	Key(ctx context.Context, chord string) error
	Type(ctx context.Context, text string) error
}
