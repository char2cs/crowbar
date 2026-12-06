package layerrule_test

import "testing"

func TestFoundationRules(t *testing.T) {
	assertPairs(t, []pair{
		{name: "domain imports domain sibling", from: "internal/domain/space", to: "internal/domain/folder", want: "domain imports nothing internal"},
		{name: "domain imports core", from: "internal/domain/space", to: "internal/core/paths", want: "domain imports nothing internal"},
		{name: "core imports domain", from: "internal/core/paths", to: "internal/domain/space"},
		{name: "core imports core", from: "internal/core/paths", to: "internal/core/config", want: "core imports domain only"},
		{name: "core imports engine", from: "internal/core/paths", to: "internal/engine/bus", want: "core imports domain only"},
		{name: "adapter imports domain", from: "internal/adapter/migration", to: "internal/domain/space"},
		{name: "adapter imports core", from: "internal/adapter/migration", to: "internal/core/paths"},
		{name: "adapter sub-package imports its parent", from: "internal/adapter/store/sqlite", to: "internal/adapter/store"},
		{name: "adapter imports the store base", from: "internal/adapter/eventstore", to: "internal/adapter/store/sqlite"},
		{name: "adapter imports sibling", from: "internal/adapter/eventstore", to: "internal/adapter/outbox", want: "adapter imports domain and core only"},
		{name: "store base imports sibling", from: "internal/adapter/store/sqlite", to: "internal/adapter/eventstore", want: "adapter imports domain and core only"},
		{name: "adapter imports engine", from: "internal/adapter/migration", to: "internal/engine/bus", want: "adapter imports domain and core only"},
	})
}
