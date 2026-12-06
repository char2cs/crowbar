package layerrule_test

import "testing"

func TestAPIRules(t *testing.T) {
	assertPairs(t, []pair{
		{name: "route imports usecase", from: "internal/api/route/resource/thread", to: "internal/app/usecase/thread"},
		{name: "route imports access", from: "internal/api/route/capability/file", to: "internal/app/access/file"},
		{name: "route imports model", from: "internal/api/route/resource/thread", to: "internal/app/model"},
		{name: "route imports problem", from: "internal/api/route/response", to: "internal/domain/problem"},
		{name: "route imports middleware", from: "internal/api/route/resource/thread", to: "internal/api/middleware"},
		{name: "stream imports bus", from: "internal/api/stream", to: "internal/engine/bus"},
		{name: "api root imports bus", from: "internal/api", to: "internal/engine/bus"},
		{name: "route imports bus", from: "internal/api/route/resource/thread", to: "internal/engine/bus", want: "engine/bus (stream) only"},
		{name: "route imports engine", from: "internal/api/route/capability/file", to: "internal/engine/workbench/file", want: "engine/bus (stream) only"},
		{name: "route imports flow", from: "internal/api/route/resource/thread", to: "internal/app/flow/newthread", want: "engine/bus (stream) only"},
		{name: "route imports repository", from: "internal/api/route/resource/space", to: "internal/app/repository/space", want: "engine/bus (stream) only"},
		{name: "route imports usecase stage", from: "internal/api/route/resource/space", to: "internal/app/usecase/space/internal/x", want: "engine/bus (stream) only"},
		{name: "internal root imports api", from: "internal", to: "internal/api"},
		{name: "command imports api", from: "cmd/crowbar", to: "internal/api"},
		{name: "tests import api", from: "tests/boot", to: "internal/api", want: "only internal.go and cmd import api"},
		{name: "engine imports api", from: "internal/engine/agent", to: "internal/api", want: "only internal.go and cmd import api"},
		{name: "unknown package imports api", from: "internal/perf", to: "internal/api/stream", want: "only internal.go and cmd import api"},
	})
}
