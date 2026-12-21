package termwait

import "context"

type Loop interface {
	Run(
		ctx context.Context,
	)
	Wake()
	Sweep(
		ctx context.Context,
	)
}
