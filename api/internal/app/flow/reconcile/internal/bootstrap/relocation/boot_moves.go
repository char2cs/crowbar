package relocation

import "context"

type BootMoves interface {
	Run(
		ctx context.Context,
	) error
}
