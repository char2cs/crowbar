package agent

import (
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/internal/data"
	"github.com/char2cs/crowbar/api/internal/internal/stack"

	"github.com/char2cs/crowbar/api/internal/adapter"
	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"
)

func agentStores(
	in stack.Layers,
	ports *engineagent.Ports,
) (
	err error,
) {
	db := in.Adapters.Store(adapter.Agents)
	if ports.ProviderPreferences, err = data.OpenRows[domainagent.ProviderPreference](db); err != nil {
		return err
	}
	if ports.ManifestFetch, err = data.OpenRows[domainagent.ModelManifestFetch](db); err != nil {
		return err
	}
	if ports.PermissionDefaults, err = data.OpenRows[setting.PermissionDefault](db); err != nil {
		return err
	}
	if ports.ClaimCancellations, err = data.OpenRows[domainagent.ClaimCancellation](db); err != nil {
		return err
	}
	ports.ChatTelemetry, err = data.OpenRows[domainagent.ChatTelemetry](db)
	return err
}
