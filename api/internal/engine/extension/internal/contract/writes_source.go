package contract

import "context"

type WritesSource interface {
	Writes(
		ctx context.Context,
	) *KeyedWrites
}
