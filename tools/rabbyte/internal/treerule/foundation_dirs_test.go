package treerule_test

import "testing"

func TestDirectoriesNameTheDomainAndCoreTree(t *testing.T) {
	tests := []struct {
		name string
		dir  string
	}{
		{name: "domain concept", dir: "internal/domain/folder/row"},
		{name: "domain stage", dir: "internal/domain/ledger/internal/lifecycle"},
		{name: "core package", dir: "internal/core/logring/stream"},
		{name: "core stage", dir: "internal/core/migrate/internal/preflight"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertListed(t, test.dir)
		})
	}
}
