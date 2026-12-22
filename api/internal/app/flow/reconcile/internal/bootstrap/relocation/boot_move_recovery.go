package relocation

import "context"

type BootMoveRecovery interface {
	Run(
		ctx context.Context,
	) error
}
