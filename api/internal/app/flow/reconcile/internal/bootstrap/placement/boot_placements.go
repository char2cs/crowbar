package placement

import "context"

type BootPlacements interface {
	Run(
		ctx context.Context,
	) error
}
