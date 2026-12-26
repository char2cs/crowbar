package operation

import "context"

type BootOperations interface {
	Run(
		ctx context.Context,
	) error
	Resume(
		ctx context.Context,
	) error
}
