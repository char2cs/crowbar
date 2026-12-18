package structure

import "context"

type MoveCanceller interface {
	CancelMove(
		ctx context.Context,
		id string,
		reason string,
	) error
}
