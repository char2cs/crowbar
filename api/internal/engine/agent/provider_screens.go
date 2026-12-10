package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type providerScreens struct {
	descriptors descriptorLookup
}

func (p providerScreens) Screens(
	ctx context.Context,
	providerID string,
) (
	port.TerminalScreens,
	bool,
) {
	d, err := p.descriptors.Get(ctx, providerID)
	if err != nil {
		return nil, false
	}
	return terminalScreens{descriptor: d}, true
}
