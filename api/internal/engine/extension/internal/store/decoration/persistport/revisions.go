package persistport

import "context"

type Revisions interface {
	Current(
		ctx context.Context,
		space string,
	) (
		uint64,
		error,
	)
	Bump(
		ctx context.Context,
		space string,
	) (
		uint64,
		error,
	)
}
