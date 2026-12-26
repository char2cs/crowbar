package bootstrap

import "context"

type Boot interface {
	Run(
		ctx context.Context,
	) error
}
