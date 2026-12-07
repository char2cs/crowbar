package migration

import (
	"context"
	"io"
)

type FolderSession interface {
	PutFolder(ctx context.Context, write FolderWrite) error
	FolderThreadMinter
	io.Closer
}
