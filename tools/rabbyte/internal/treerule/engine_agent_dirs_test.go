package treerule_test

import "testing"

func TestDirectoriesListAgentStages(t *testing.T) {
	for _, dir := range []string{
		"internal/engine/agent/internal/service/run",
		"internal/engine/agent/port/terminal",
		"internal/engine/agent/internal/thread/starter",
	} {
		assertListed(t, dir)
	}
}
