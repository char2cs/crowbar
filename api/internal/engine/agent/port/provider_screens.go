package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type ProviderScreens interface {
	Screens(
		ctx context.Context,
		providerID string,
	) (
		terminal.Screens,
		bool,
	)
}
