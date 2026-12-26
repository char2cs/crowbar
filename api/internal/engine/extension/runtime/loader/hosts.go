package loader

import (
	"context"

	"github.com/partite-ai/wacogo"
)

type Hosts interface {
	Options() (options []wacogo.InstantiateOption)
	Close(ctx context.Context) (err error)
}
