package treerule_test

import "testing"

func TestDirectoriesListEngineStages(t *testing.T) {
	for _, dir := range []string{
		"internal/engine/agent",
		"internal/engine/extension",
		"internal/engine/workbench/file",
	} {
		assertListed(t, dir)
	}
}
