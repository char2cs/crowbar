package migration

import (
	"context"
	"io"
)

type ThreadSession interface {
	PutThread(ctx context.Context, write ThreadWrite) error
	io.Closer
}
