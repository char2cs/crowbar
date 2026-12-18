package place

import (
	"sync"

	"gorm.io/gorm/schema"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/model"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

const (
	SpaceFile     = "space.db"
	ClientFile    = "client.db"
	OperationFile = "operation.db"
	AgentsFile    = "agents.db"
	TerminalFile  = "terminal.db"
)

type splitRoute struct {
	model  any
	target string
}

func viewRoutes() (
	routes []splitRoute,
) {
	return []splitRoute{
		{workspace.Project{}, SpaceFile},
		{model.Client{}, ClientFile},
		{model.TerminalProfile{}, TerminalFile},
		{model.AgentProviderPreference{}, AgentsFile},
		{model.AgentPermissionDefault{}, AgentsFile},
		{model.AgentModelManifestFetch{}, AgentsFile},
		{model.AgentChatTelemetry{}, AgentsFile},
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
