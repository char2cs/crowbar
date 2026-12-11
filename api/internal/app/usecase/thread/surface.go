package thread

import "context"

type Surface interface {
	SwitchToTerminal(
		ctx context.Context,
		id string,
	) error
	SwitchToNative(
		ctx context.Context,
		id string,
	) error
}
