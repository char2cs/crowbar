package internal

import "context"

type closer func(ctx context.Context) error
