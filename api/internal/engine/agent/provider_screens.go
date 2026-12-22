package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type providerScreens struct {
	descriptors descriptorLookup
}

func (p providerScreens) Screens(
	ctx context.Context,
	providerID string,
) (
	terminal.Screens,
	bool,
) {
	d, err := p.descriptors.Get(ctx, providerID)
	if err != nil {
		return nil, false
	}
	return terminalScreens{descriptor: d}, true
}
