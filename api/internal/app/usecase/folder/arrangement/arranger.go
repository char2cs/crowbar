package arrangement

import "context"

type Arranger interface {
	Move(
		ctx context.Context,
		in MoveInput,
	) error
	Reorder(
		ctx context.Context,
		in ReorderInput,
	) error
	Delete(
		ctx context.Context,
		space string,
		id string,
	) error
}
