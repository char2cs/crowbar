package arrangement

import "context"

type Arranger interface {
	Move(
		ctx context.Context,
		in MoveInput,
	) error
	Delete(
		ctx context.Context,
		in DeleteInput,
	) error
}
