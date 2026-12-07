package watch

import "context"

type command func(
	ctx context.Context,
	handles map[string]*handle,
)
