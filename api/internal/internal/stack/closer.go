package stack

import "context"

type Closer func(ctx context.Context) error
