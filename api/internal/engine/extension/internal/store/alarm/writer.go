package alarm

import "context"

type Writer interface {
	Put(
		ctx context.Context,
		record Record,
	) error
	Drop(
		ctx context.Context,
		record Record,
	) error
}
