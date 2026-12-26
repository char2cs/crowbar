package lease

import "context"

type BootLeases interface {
	Run(
		ctx context.Context,
	) error
}
