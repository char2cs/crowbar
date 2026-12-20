package policy_test

import "testing"

func TestAgentStageRule(t *testing.T) {
	const stages = "internal/engine/agent/internal/"
	assertPairs(t, []pair{
		{name: "thread imports transcript", from: stages + "thread", to: stages + "transcript"},
		{name: "thread imports domain", from: stages + "thread", to: "internal/domain/space"},
		{name: "thread imports port", from: stages + "thread", to: "internal/engine/agent/port"},
		{name: "thread imports spawn", from: stages + "thread", to: stages + "spawn", want: "agent stage thread may import only transcript, model, domain, port"},
		{name: "thread imports core", from: stages + "thread", to: "internal/core/paths", want: "agent stage thread may import only"},
		{name: "transcript imports thread", from: stages + "transcript", to: stages + "thread", want: "agent stage transcript may import only model, domain, port"},
		{name: "provider imports descriptor", from: stages + "provider", to: "internal/engine/agent/descriptor"},
		{name: "provider imports spawn", from: stages + "provider", to: stages + "spawn", want: "agent stage provider may import only"},
		{name: "discovery imports core", from: stages + "discovery", to: "internal/core/paths"},
		{name: "discovery imports domain", from: stages + "discovery", to: "internal/domain/space", want: "agent stage discovery may import only"},
		{name: "spawn imports model", from: stages + "spawn", to: stages + "model"},
		{name: "spawn imports protocol", from: stages + "spawn", to: stages + "protocol", want: "agent stage spawn may import only"},
		{name: "protocol imports mapping", from: stages + "protocol", to: stages + "mapping"},
		{name: "protocol imports domain", from: stages + "protocol", to: "internal/domain/space", want: "agent stage protocol may import only"},
		{name: "mapping imports protocol", from: stages + "mapping", to: stages + "protocol", want: "agent stage mapping may import only model, descriptor"},
		{name: "hook imports thread", from: stages + "hook", to: stages + "thread"},
		{name: "hook imports lifecycle", from: stages + "hook", to: stages + "lifecycle", want: "agent stage hook may import only"},
		{name: "mcpinject imports descriptor", from: stages + "mcpinject", to: "internal/engine/agent/descriptor"},
		{name: "mcpinject imports thread", from: stages + "mcpinject", to: stages + "thread", want: "agent stage mcpinject may import only"},
		{name: "lifecycle imports mcpinject", from: stages + "lifecycle", to: stages + "mcpinject"},
		{name: "lifecycle imports hook", from: stages + "lifecycle", to: stages + "hook", want: "agent stage lifecycle may import only"},
		{name: "prompt imports thread", from: stages + "prompt", to: stages + "thread"},
		{name: "attachment imports port", from: stages + "attachment", to: "internal/engine/agent/port"},
		{name: "attachment imports thread", from: stages + "attachment", to: stages + "thread", want: "agent stage attachment may import only"},
		{name: "snapshot imports transcript", from: stages + "snapshot", to: stages + "transcript"},
		{name: "snapshot imports spawn", from: stages + "snapshot", to: stages + "spawn", want: "agent stage snapshot may import only"},
		{name: "discovery imports model", from: stages + "discovery", to: stages + "model"},
		{name: "snapshot imports model", from: stages + "snapshot", to: stages + "model"},
		{name: "prompt imports model", from: stages + "prompt", to: stages + "model"},
		{name: "prompt imports port", from: stages + "prompt", to: "internal/engine/agent/port"},
		{name: "mapping imports port", from: stages + "mapping", to: "internal/engine/agent/port"},
		{name: "thread imports a port sub-package", from: stages + "thread", to: "internal/engine/agent/port/lifecycle"},
		{name: "mapping imports a nested port sub-package", from: stages + "mapping", to: "internal/engine/agent/port/lifecycle/event"},
		{name: "thread imports a sibling sub-package of its own stage", from: stages + "thread/a", to: stages + "thread/b", want: "agent stage thread may import only"},
		{name: "stage sub-package imports stage internal", from: stages + "thread/a", to: stages + "thread/internal/x", want: "agent stage thread may import only"},
		{name: "unlisted stage is unrestricted", from: stages + "extra", to: stages + "thread"},
		{name: "agent root is unrestricted", from: "internal/engine/agent", to: stages + "thread"},
		{name: "another engine stage is unrestricted", from: "internal/engine/extension/internal/pool", to: "internal/engine/extension/internal/contract"},
	})
}
