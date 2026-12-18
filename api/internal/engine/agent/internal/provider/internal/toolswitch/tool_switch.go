package toolswitch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ToolSwitch struct {
	prefs port.Store[domain.AgentProviderPreference, string]
}

func NewToolSwitch(
	prefs port.Store[domain.AgentProviderPreference, string],
) *ToolSwitch {
	return &ToolSwitch{prefs: prefs}
}

func (s *ToolSwitch) MCPEnabled(
	ctx context.Context,
	id string,
) (
	enabled bool,
	err error,
) {
	pref, err := s.prefs.FindByKey(ctx, id)
	if err != nil {
		return false, fmt.Errorf("agent: provider mcp preference %q: %w", id, err)
	}
	return pref == nil || !pref.MCPDisabled, nil
}
