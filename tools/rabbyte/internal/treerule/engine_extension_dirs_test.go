package treerule_test

import "testing"

func TestDirectoriesListExtensionStages(t *testing.T) {
	for _, dir := range []string{
		"internal/engine/extension/internal/bundle",
		"internal/engine/extension/registry/internal/enabled",
	} {
		assertListed(t, dir)
	}
}
