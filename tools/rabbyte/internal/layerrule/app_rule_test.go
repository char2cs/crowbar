package layerrule_test

import "testing"

func TestAppRules(t *testing.T) {
	assertPairs(t, []pair{
		{name: "repository imports adapter", from: "internal/app/repository/space", to: "internal/adapter"},
		{name: "repository imports bus root", from: "internal/app/repository/space", to: "internal/engine/bus"},
		{name: "repository imports own stage", from: "internal/app/repository/space", to: "internal/app/repository/space/internal/store"},
		{name: "repository stage imports sibling stage", from: "internal/app/repository/space/internal/command", to: "internal/app/repository/space/internal/store"},
		{name: "repository imports another engine", from: "internal/app/repository/space", to: "internal/engine/agent", want: "adapter, domain, core and engine/bus only"},
		{name: "repository imports another repository", from: "internal/app/repository/space", to: "internal/app/repository/folder", want: "adapter, domain, core and engine/bus only"},
		{name: "repository imports bus stage", from: "internal/app/repository/space", to: "internal/engine/bus/internal/log", want: "adapter, domain, core and engine/bus only"},
		{name: "flow imports repository root", from: "internal/app/flow/structure", to: "internal/app/repository/folder"},
		{name: "flow imports engine root", from: "internal/app/flow/structure", to: "internal/engine/agent"},
		{name: "flow imports sub-engine root", from: "internal/app/flow/toolset", to: "internal/engine/extension/registry"},
		{name: "flow imports engine port", from: "internal/app/flow/structure", to: "internal/engine/agent/port", want: "repository and engine roots only"},
		{name: "flow imports repository stage", from: "internal/app/flow/structure", to: "internal/app/repository/folder/internal/store", want: "repository and engine roots only"},
		{name: "flow imports adapter", from: "internal/app/flow/structure", to: "internal/adapter", want: "repository and engine roots only"},
		{name: "flow imports usecase", from: "internal/app/flow/structure", to: "internal/app/usecase/thread", want: "repository and engine roots only"},
		{name: "usecase imports flow", from: "internal/app/usecase/thread", to: "internal/app/flow/newthread"},
		{name: "usecase imports repository", from: "internal/app/usecase/space", to: "internal/app/repository/space"},
		{name: "usecase imports engine root", from: "internal/app/usecase/thread", to: "internal/engine/agent"},
		{name: "usecase imports model", from: "internal/app/usecase/thread", to: "internal/app/model"},
		{name: "usecase imports another usecase", from: "internal/app/usecase/thread", to: "internal/app/usecase/folder", want: "never another usecase"},
		{name: "usecase imports access", from: "internal/app/usecase/thread", to: "internal/app/access/file", want: "never another usecase"},
		{name: "access imports engine root", from: "internal/app/access/file", to: "internal/engine/workbench/file"},
		{name: "access imports folder repository", from: "internal/app/access/file", to: "internal/app/repository/folder"},
		{name: "access imports toolset flow", from: "internal/app/access/mcp", to: "internal/app/flow/toolset"},
		{name: "access imports another repository", from: "internal/app/access/file", to: "internal/app/repository/space", want: "repository/folder and flow/toolset only"},
		{name: "access imports another flow", from: "internal/app/access/file", to: "internal/app/flow/structure", want: "repository/folder and flow/toolset only"},
		{name: "access imports access", from: "internal/app/access/file", to: "internal/app/access/search", want: "repository/folder and flow/toolset only"},
		{name: "model imports domain", from: "internal/app/model", to: "internal/domain/problem"},
		{name: "model imports api", from: "internal/app/model", to: "internal/api/stream", want: "app never imports api"},
		{name: "app root imports api", from: "internal/app", to: "internal/api", want: "app never imports api"},
		{name: "usecase imports api", from: "internal/app/usecase/thread", to: "internal/api/route/response", want: "app never imports api"},
	})
}
