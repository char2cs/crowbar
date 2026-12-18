package surface

import "context"

type SurfaceSetter interface {
	SetSurface(
		ctx context.Context,
		id string,
		surface string,
	) (
		terminalSessionID string,
		err error,
	)
}
