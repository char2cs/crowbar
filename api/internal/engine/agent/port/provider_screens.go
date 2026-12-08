package port

import "context"

type ProviderScreens interface {
	Screens(
		ctx context.Context,
		providerID string,
	) (
		TerminalScreens,
		bool,
	)
}
