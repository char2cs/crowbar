package provider

import "context"

type Gate interface {
	Blocked(
		ctx context.Context,
	) (
		map[string]error,
		error,
	)
}
