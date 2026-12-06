package layerrule_test

import "testing"

func TestEngineRules(t *testing.T) {
	assertPairs(t, []pair{
		{name: "engine imports another engine", from: "internal/engine/agent", to: "internal/engine/bus", want: "never imports another engine"},
		{name: "stage imports another engine", from: "internal/engine/agent/internal/spawn", to: "internal/engine/workbench/terminal", want: "never imports another engine"},
		{name: "extension imports its registry", from: "internal/engine/extension", to: "internal/engine/extension/registry"},
		{name: "extension stage imports registry root", from: "internal/engine/extension/internal/pool", to: "internal/engine/extension/registry"},
		{name: "extension stage imports runtime root", from: "internal/engine/extension/internal/contract", to: "internal/engine/extension/runtime"},
		{name: "stage imports sibling stage", from: "internal/engine/agent/internal/prompt", to: "internal/engine/agent/internal/thread"},
		{name: "stage imports own port", from: "internal/engine/agent/internal/spawn", to: "internal/engine/agent/port"},
		{name: "stage imports own root", from: "internal/engine/agent/internal/spawn", to: "internal/engine/agent", want: "never imports its own root"},
		{name: "sub-engine stage imports its root", from: "internal/engine/extension/broker/internal/fs", to: "internal/engine/extension/broker", want: "never imports its own root"},
		{name: "engine imports domain and core", from: "internal/engine/bus", to: "internal/core/safego"},
		{name: "engine imports adapter", from: "internal/engine/bus", to: "internal/adapter", want: "only through its ports"},
		{name: "engine imports app", from: "internal/engine/agent/internal/hook", to: "internal/app/repository/folder", want: "only through its ports"},
		{name: "port imports domain", from: "internal/engine/agent/port", to: "internal/domain/space"},
		{name: "port imports core", from: "internal/engine/agent/port", to: "internal/core/paths", want: "leaves"},
		{name: "model imports domain", from: "internal/engine/agent/internal/model", to: "internal/domain/space"},
		{name: "model imports engine", from: "internal/engine/agent/internal/model", to: "internal/engine/agent/port", want: "leaves"},
		{name: "port imports own model", from: "internal/engine/agent/port", to: "internal/engine/agent/internal/model"},
		{name: "port imports another engine model", from: "internal/engine/agent/port", to: "internal/engine/extension/internal/model", want: "leaves"},
		{name: "port imports a stage", from: "internal/engine/agent/port", to: "internal/engine/agent/internal/thread", want: "leaves"},
		{name: "workbench sub-engines are separate engines", from: "internal/engine/workbench/file", to: "internal/engine/workbench/search", want: "never imports another engine"},
		{name: "workbench sub-engine stage imports another sub-engine", from: "internal/engine/workbench/file/internal/tree", to: "internal/engine/workbench/search", want: "never imports another engine"},
		{name: "workbench sub-engine stage imports a sibling stage", from: "internal/engine/workbench/file/internal/tree", to: "internal/engine/workbench/file/internal/content"},
		{name: "workbench sub-engine stage imports its root", from: "internal/engine/workbench/file/internal/tree", to: "internal/engine/workbench/file", want: "never imports its own root"},
		{name: "workbench root imports its sub-engine", from: "internal/engine/workbench", to: "internal/engine/workbench/file"},
		{name: "sub-engine imports the workbench root", from: "internal/engine/workbench/file", to: "internal/engine/workbench", want: "never imports another engine"},
		{name: "engine container imports roots", from: "internal/engine", to: "internal/engine/agent"},
	})
}
