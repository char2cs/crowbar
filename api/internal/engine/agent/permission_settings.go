package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

type permissionSettings struct {
	defaults    *provider.Level
	descriptors *descriptor.Registry
	levels      *permission.Levels
}

func (p permissionSettings) Default(
	ctx context.Context,
) (
	string,
	error,
) {
	return p.defaults.Get(ctx)
}

func (p permissionSettings) Levels(
	ctx context.Context,
	providerID string,
) (
	[]string,
	error,
) {
	d, err := p.descriptors.Get(ctx, providerID, nil)
	if err != nil {
		return nil, fmt.Errorf("agent: permission levels of %q: %w", providerID, err)
	}
	return p.levels.Available(d), nil
}
