package migration

import (
	"sync"

	"gorm.io/gorm/schema"
)

const (
	spaceFile     = "space.db"
	clientFile    = "client.db"
	operationFile = "operation.db"
	agentsFile    = "agents.db"
	terminalFile  = "terminal.db"
)

type splitRoute struct {
	model  any
	target string
}

func viewRoutes() (
	routes []splitRoute,
) {
	return []splitRoute{
		{legacyProject{}, spaceFile},
		{legacyClient{}, clientFile},
		{legacyTerminalProfile{}, terminalFile},
		{legacyTerminalSession{}, terminalFile},
		{legacyAgentProviderPreference{}, agentsFile},
		{legacyAgentPermissionDefault{}, agentsFile},
		{legacyAgentModelManifestFetch{}, agentsFile},
		{legacyAgentChatTelemetry{}, agentsFile},
	}
}

func viewTargets() (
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

func ownerWrittenTables() (
	tables []string,
) {
	return []string{"outbox", "events", "deliveries"}
}
