package limit

import (
	"cmp"
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
)

type declaredLimits struct {
	registry descriptor.Registry
}

func New(
	registry descriptor.Registry,
) ToolLimits {
	return declaredLimits{registry: registry}
}

func (l declaredLimits) List(
	ctx context.Context,
) (
	limits []tool.Limits,
	err error,
) {
	listed, err := l.registry.List(ctx, lookup.NewOverrideCheck(l.registry))
	if err != nil {
		return nil, fmt.Errorf("agent: tool limits: %w", err)
	}
	for _, d := range listed {
		limits = append(limits, tool.Limits{
			ProviderID:  d.ID,
			DisplayName: cmp.Or(d.DisplayName, d.ID),
			Servers:     d.MCPWire.ServerLimit(),
			Wait:        d.MCPWire.ToolWait(),
		})
	}
	return limits, nil
}
