package surface

import "context"

type Surface interface {
	SwitchToTerminal(
		ctx context.Context,
		id string,
	) (
		terminalSessionID string,
		err error,
	)
	SwitchToNative(
		ctx context.Context,
		id string,
	) error
}

func New(
	surfaces SurfaceSetter,
) Surface {
	return &surfaceService{surfaces: surfaces}
}
