package internal

import "context"

type ExpiredLeases func(ctx context.Context) (int, error)
