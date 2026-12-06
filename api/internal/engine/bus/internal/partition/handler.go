package partition

import "context"

type Handler[E any] func(
	ctx context.Context,
	key Key,
	event E,
) Outcome
