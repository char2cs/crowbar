package migration

import (
	"sync"

	"gorm.io/gorm/schema"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const (
	spaceFile     = "space.db"
	clientFile    = "client.db"
	operationFile = "operation.db"
	agentsFile    = "agents.db"
	terminalFile  = "terminal.db"
	outboxTable   = "outbox"
)

type splitRoute struct {
	model  any
	target string
}

func viewRoutes() (
	routes []splitRoute,
) {
	return []splitRoute{
		{domain.Project{}, spaceFile},
		{domain.Client{}, clientFile},
		{domain.Operation{}, operationFile},
		{domain.TerminalProfile{}, terminalFile},
		{domain.TerminalSession{}, terminalFile},
		{domain.AgentProviderPreference{}, agentsFile},
		{domain.AgentPermissionDefault{}, agentsFile},
		{domain.AgentModelManifestFetch{}, agentsFile},
		{domain.AgentChatTelemetry{}, agentsFile},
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
