package folder

import (
	"context"
)

type ThreadMinter interface {
	MintThread(ctx context.Context, thread Thread) error
}
