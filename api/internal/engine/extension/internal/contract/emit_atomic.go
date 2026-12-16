package contract

import "context"

type EmitAtomic interface {
	Atomically(
		ctx context.Context,
		fn func(native any) error,
	) error
}
