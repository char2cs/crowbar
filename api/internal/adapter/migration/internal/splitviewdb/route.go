package splitviewdb

import (
	"sync"

	"gorm.io/gorm/schema"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb/model"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
)

type route struct {
	model  any
	target string
}

func viewRoutes() (
	routes []route,
) {
	return []route{
		{legacy.Project{}, location.SpaceFile},
		{model.Client{}, location.ClientFile},
		{model.TerminalProfile{}, location.TerminalFile},
		{model.AgentProviderPreference{}, location.AgentsFile},
		{model.AgentPermissionDefault{}, location.AgentsFile},
		{model.AgentModelManifestFetch{}, location.AgentsFile},
		{model.AgentChatTelemetry{}, location.AgentsFile},
	}
}

func ViewTargets() (
	targets map[string]string,
	err error,
) {
	targets = map[string]string{}
	cache := &sync.Map{}
	for _, route := range viewRoutes() {
		parsed, err := schema.Parse(route.model, cache, schema.NamingStrategy{})
		if err != nil {
			return nil, err
		}
		targets[parsed.Table] = route.target
	}
	return targets, nil
}

func OwnerWrittenTables() (
	tables []string,
) {
	return []string{"outbox", "events", "deliveries", "receipts"}
}
