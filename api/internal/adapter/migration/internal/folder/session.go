package folder

import (
	"context"
	"io"
)

type Session interface {
	PutFolder(ctx context.Context, write Write) error
	ThreadMinter
	io.Closer
}
