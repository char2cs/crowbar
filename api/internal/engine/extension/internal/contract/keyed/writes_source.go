package keyed

import "context"

type WritesSource interface {
	Writes(
		ctx context.Context,
	) *Writes
}
