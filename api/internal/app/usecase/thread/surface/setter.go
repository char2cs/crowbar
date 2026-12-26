package surface

import "context"

type Setter interface {
	SetSurface(
		ctx context.Context,
		id string,
		surface string,
	) (
		terminalSessionID string,
		err error,
	)
}
