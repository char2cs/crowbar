package screen

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type providerScreens struct {
	descriptorOf func(
		ctx context.Context,
		providerID string,
	) (
		*descriptor.Descriptor,
		error,
	)
}

func NewProviderScreens(
	descriptorOf func(
		ctx context.Context,
		providerID string,
	) (
		*descriptor.Descriptor,
		error,
	),
) port.ProviderScreens {
	return providerScreens{descriptorOf: descriptorOf}
}

func (p providerScreens) Screens(
	ctx context.Context,
	providerID string,
) (
	terminal.Screens,
	bool,
) {
	d, err := p.descriptorOf(ctx, providerID)
	if err != nil {
		return nil, false
	}
	return NewTerminalScreens(d), true
}
