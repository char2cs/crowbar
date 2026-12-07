package decoration

import "context"

type Scanner interface {
	Scan(
		ctx context.Context,
		scope Scope,
	) (
		[]Entry,
		error,
	)
}
