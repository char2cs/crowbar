package wasi

import (
	"context"

	"github.com/partite-ai/wacogo"
)

type Stub interface {
	Imports() (imports []wacogo.InstantiateOption)
	Close(ctx context.Context) (err error)
}
