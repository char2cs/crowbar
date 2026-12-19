package toolswitch

import (
	"context"
	"fmt"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Switch struct {
	prefs port.Store[domainagent.ProviderPreference, string]
}

func NewSwitch(
	prefs port.Store[domainagent.ProviderPreference, string],
) *Switch {
	return &Switch{prefs: prefs}
}

func (s *Switch) MCPEnabled(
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
