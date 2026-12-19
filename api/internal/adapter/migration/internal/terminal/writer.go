package terminal

import (
	"context"
	"io"
)

type Writer interface {
	PutSession(ctx context.Context, record Record) error
	io.Closer
}
