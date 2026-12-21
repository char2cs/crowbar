package treerule

import "slices"

func Directories() []string {
	return named()
}

func Allowed() []string {
	return slices.Concat(named(), leaves(), generated())
}

func named() []string {
	return slices.Concat(
		foundationDirs(),
		engineDirs(),
		storageDirs(),
		apiDirs(),
		toolDirs(),
		commandDirs(),
		stackDirs(),
		witbindDirs(),
	)
}

func foundationDirs() []string {
	return []string{
		"cmd/crowbar",
		"internal",
		"internal/domain",
		"internal/domain/space",
		"internal/domain/folder",
		"internal/domain/client",
		"internal/domain/setting",
		"internal/domain/operation",
		"internal/domain/event",
		"internal/domain/problem",
		"internal/domain/ledger",
		"internal/domain/lsp",
		"internal/core/config",
		"internal/core/paths",
		"internal/core/hookurl",
		"internal/core/home",
		"internal/core/logring",
		"internal/core/perf",
		"internal/core/metadata",
		"internal/core/gateway",
		"internal/core/ipc",
		"internal/core/shellenv",
		"internal/core/binpath",
		"internal/core/bootgate",
		"internal/core/exposure",
		"internal/core/tlsid",
		"internal/core/migrate",
		"internal/core/readonce",
		"internal/core/safego",
		"internal/core/svgicon",
	}
}

func engineDirs() []string {
	return slices.Concat(engineAgentDirs(), engineExtensionDirs(), engineWorkbenchDirs())
}

func engineAgentDirs() []string {
	return []string{
		"internal/engine",
		"internal/engine/agent",
		"internal/engine/agent/internal/thread",
		"internal/engine/agent/internal/transcript",
		"internal/engine/agent/internal/provider",
		"internal/engine/agent/internal/discovery",
		"internal/engine/agent/internal/spawn",
		"internal/engine/agent/internal/protocol",
		"internal/engine/agent/internal/mapping",
		"internal/engine/agent/internal/lifecycle",
		"internal/engine/agent/internal/prompt",
		"internal/engine/agent/internal/attachment",
		"internal/engine/agent/internal/hook",
		"internal/engine/agent/internal/mcpinject",
		"internal/engine/agent/internal/snapshot",
		"internal/engine/agent/internal/model/activity",
		"internal/engine/agent/internal/model/answer",
		"internal/engine/agent/internal/model/canonical",
		"internal/engine/agent/internal/model/canonical/choice",
		"internal/engine/agent/internal/model/canonical/plan",
		"internal/engine/agent/internal/model/canonical/subagent",
		"internal/engine/agent/internal/model/canonical/tool",
		"internal/engine/agent/internal/model/canonical/turn",
		"internal/engine/agent/internal/model/delivery",
		"internal/engine/agent/internal/model/event",
		"internal/engine/agent/internal/model/ledger",
		"internal/engine/agent/internal/model/ledger/prompt",
		"internal/engine/agent/internal/model/ledger/runner",
		"internal/engine/agent/internal/model/ledger/session",
		"internal/engine/agent/internal/model/problem",
		"internal/engine/agent/internal/model/provider",
		"internal/engine/agent/internal/model/record",
		"internal/engine/agent/internal/model/record/command",
		"internal/engine/agent/internal/model/record/creation",
		"internal/engine/agent/internal/model/selection",
		"internal/engine/agent/internal/model/slash",
		"internal/engine/agent/internal/model/spawn",
		"internal/engine/agent/internal/model/submission",
		"internal/engine/agent/internal/model/telemetry",
		"internal/engine/agent/internal/model/template",
		"internal/engine/agent/internal/model/terminal",
		"internal/engine/agent/internal/prompt/answer",
		"internal/engine/agent/internal/prompt/answer/internal/desk",
		"internal/engine/agent/internal/prompt/answer/internal/desk/internal/role",
		"internal/engine/agent/internal/prompt/carrier",
		"internal/engine/agent/internal/prompt/delivery",
		"internal/engine/agent/internal/prompt/entry",
		"internal/engine/agent/internal/prompt/guard",
		"internal/engine/agent/internal/prompt/injection",
		"internal/engine/agent/internal/prompt/launch",
		"internal/engine/agent/internal/prompt/reference",
		"internal/engine/agent/internal/prompt/relay",
		"internal/engine/agent/internal/prompt/retractor",
		"internal/engine/agent/internal/prompt/reviver",
		"internal/engine/agent/internal/prompt/sender",
		"internal/engine/agent/internal/prompt/settler",
		"internal/engine/agent/internal/prompt/staged",
		"internal/engine/agent/internal/prompt/switcher",
		"internal/engine/agent/internal/prompt/target",
		"internal/engine/agent/internal/prompt/termanswer",
		"internal/engine/agent/internal/prompt/termcommand",
		"internal/engine/agent/internal/prompt/termwait",
		"internal/engine/agent/internal/prompt/termwait/internal/frame",
		"internal/engine/agent/internal/prompt/termwait/source",
		"internal/engine/agent/internal/prompt/typed",
		"internal/engine/agent/internal/prompt/typed/internal/composer",
		"internal/engine/agent/internal/prompt/typed/internal/sigil",
		"internal/engine/agent/internal/thread/binding",
		"internal/engine/agent/internal/thread/creator",
		"internal/engine/agent/internal/thread/exclusion",
		"internal/engine/agent/internal/thread/failer",
		"internal/engine/agent/internal/thread/importer",
		"internal/engine/agent/internal/thread/lease",
		"internal/engine/agent/internal/thread/link",
		"internal/engine/agent/internal/thread/mover",
		"internal/engine/agent/internal/thread/presence",
		"internal/engine/agent/internal/thread/progress",
		"internal/engine/agent/internal/thread/recoverer",
		"internal/engine/agent/internal/thread/registry",
		"internal/engine/agent/internal/thread/remover",
		"internal/engine/agent/internal/thread/renamer",
		"internal/engine/agent/internal/thread/retrier",
		"internal/engine/agent/internal/thread/setter",
		"internal/engine/agent/internal/thread/starter",
		"internal/engine/agent/internal/thread/store",
		"internal/engine/agent/internal/thread/store/internal/projection",
		"internal/engine/agent/internal/thread/store/internal/role",
		"internal/engine/agent/internal/thread/store/internal/row",
		"internal/engine/agent/internal/thread/table",
		"internal/engine/agent/internal/thread/table/internal/exit",
		"internal/engine/agent/internal/thread/table/internal/roster",
		"internal/engine/agent/descriptor",
		"internal/engine/agent/descriptor/internal/spec",
		"internal/engine/agent/descriptor/internal/parse",
		"internal/engine/agent/descriptor/internal/rule",
		"internal/engine/agent/descriptor/internal/conform",
	}
}

func engineExtensionDirs() []string {
	return []string{
		"internal/engine/extension",
		"internal/engine/extension/internal/bundle",
		"internal/engine/extension/internal/pool",
		"internal/engine/extension/internal/containment",
		"internal/engine/extension/internal/contract",
		"internal/engine/extension/internal/schedule",
		"internal/engine/extension/internal/continuation",
		"internal/engine/extension/internal/pool/internal/model",
		"internal/engine/extension/internal/pool/internal/role",
		"internal/engine/extension/internal/pool/internal/seat",
		"internal/engine/extension/internal/containment/internal/role",
		"internal/engine/extension/internal/continuation/internal/role",
		"internal/engine/extension/internal/schedule/internal/model",
		"internal/engine/extension/internal/schedule/internal/role",
		"internal/engine/extension/internal/store/decoration",
		"internal/engine/extension/internal/store/constraint",
		"internal/engine/extension/internal/store/idempotency",
		"internal/engine/extension/registry",
		"internal/engine/extension/registry/internal/manifest",
		"internal/engine/extension/registry/internal/contribution",
		"internal/engine/extension/registry/internal/tool",
		"internal/engine/extension/registry/internal/record",
		"internal/engine/extension/registry/internal/grant",
		"internal/engine/extension/runtime",
		"internal/engine/extension/runtime/budget",
		"internal/engine/extension/runtime/budget/internal/block",
		"internal/engine/extension/runtime/budget/internal/wrap",
		"internal/engine/extension/runtime/cpu",
		"internal/engine/extension/runtime/crash",
		"internal/engine/extension/runtime/guest",
		"internal/engine/extension/runtime/loader",
		"internal/engine/extension/runtime/memory",
		"internal/engine/extension/runtime/wit",
		"internal/engine/extension/runtime/internal/compilecache",
		"internal/engine/extension/runtime/internal/check",
		"internal/engine/extension/runtime/internal/dispatch",
		"internal/engine/extension/runtime/internal/dispatch/env",
		"internal/engine/extension/runtime/internal/dispatch/scope",
		"internal/engine/extension/runtime/internal/dispatch/signal",
		"internal/engine/extension/runtime/internal/dispatch/state",
		"internal/engine/extension/runtime/internal/dispatch/system",
		"internal/engine/extension/runtime/internal/dispatch/workspace",
		"internal/engine/extension/runtime/internal/instance",
		"internal/engine/extension/runtime/internal/owned",
		"internal/engine/extension/runtime/internal/owned/internal/lease",
		"internal/engine/extension/runtime/internal/owned/internal/process",
		"internal/engine/extension/runtime/internal/owned/internal/operation",
		"internal/engine/extension/runtime/internal/wasi",
		"internal/engine/extension/runtime/internal/wasi/internal/provider",
		"internal/engine/extension/broker",
		"internal/engine/extension/broker/internal/process",
		"internal/engine/extension/broker/internal/template",
		"internal/engine/extension/broker/internal/fs",
		"internal/engine/extension/broker/internal/net",
		"internal/engine/extension/broker/internal/clock",
		"internal/engine/extension/broker/internal/fs/internal/place",
		"internal/engine/extension/broker/internal/orphan",
		"internal/engine/extension/broker/internal/orphan/internal/identity",
		"internal/engine/extension/broker/internal/redact",
		"internal/engine/extension/broker/internal/slot",
		"internal/engine/extension/broker/internal/secret",
	}
}

func engineWorkbenchDirs() []string {
	return []string{
		"internal/engine/workbench/file",
		"internal/engine/workbench/file/internal/content",
		"internal/engine/workbench/file/internal/mutate",
		"internal/engine/workbench/file/internal/tree",
		"internal/engine/workbench/file/internal/watch",
		"internal/engine/workbench/search",
		"internal/engine/workbench/search/internal/walk",
		"internal/engine/workbench/search/internal/match",
		"internal/engine/workbench/search/internal/replace",
		"internal/engine/workbench/terminal",
		"internal/engine/workbench/terminal/internal/persistence",
		"internal/engine/workbench/terminal/internal/profile",
		"internal/engine/workbench/terminal/internal/session",
		"internal/engine/workbench/browser",
		"internal/engine/workbench/lsp",
		"internal/engine/workbench/lsp/internal/convert",
		"internal/engine/workbench/lsp/internal/manager",
		"internal/engine/workbench/lsp/internal/protocol",
		"internal/engine/workbench/lsp/internal/registry",
		"internal/engine/workbench/lsp/internal/semtok",
		"internal/engine/workbench/lsp/internal/server",
		"internal/engine/mcp",
		"internal/engine/mcp/internal/protocol",
		"internal/engine/mcp/internal/result",
		"internal/engine/mcp/internal/image",
		"internal/engine/bus",
		"internal/engine/bus/internal/log",
		"internal/engine/bus/internal/outbox",
		"internal/engine/bus/internal/partition",
		"internal/engine/bus/internal/deadletter",
		"internal/engine/bus/internal/signal",
		"internal/engine/bus/internal/cursor",
		"internal/engine/bus/internal/fanout",
	}
}

func storageDirs() []string {
	return slices.Concat(adapterDirs(), repositoryDirs(), usecaseDirs(), accessDirs())
}

func adapterDirs() []string {
	return []string{
		"internal/adapter",
		"internal/adapter/store",
		"internal/adapter/store/ledger",
		"internal/adapter/store/sqlite",
		"internal/adapter/extension",
		"internal/adapter/eventstore",
		"internal/adapter/blob",
		"internal/adapter/log",
		"internal/adapter/outbox",
		"internal/adapter/migration",
		"internal/app",
		"internal/app/model",
	}
}

func repositoryDirs() []string {
	return []string{
		"internal/app/repository/space",
		"internal/app/repository/folder",
		"internal/app/repository/client",
		"internal/app/repository/setting",
		"internal/app/repository/operation",
		"internal/app/repository/space/internal/command",
		"internal/app/repository/space/internal/store",
		"internal/app/repository/folder/internal/command",
		"internal/app/repository/folder/internal/store",
		"internal/app/repository/client/internal/command",
		"internal/app/repository/client/internal/store",
		"internal/app/repository/setting/internal/command",
		"internal/app/repository/setting/internal/store",
		"internal/app/repository/operation/internal/command",
		"internal/app/repository/operation/internal/store",
		"internal/app/repository/folder/internal/access",
		"internal/app/repository/folder/internal/agent",
		"internal/app/repository/folder/internal/extension",
		"internal/app/repository/folder/internal/migrate",
		"internal/app/repository/folder/internal/query",
		"internal/app/repository/folder/internal/spot",
		"internal/app/repository/folder/internal/trust",
		"internal/app/repository/folder/internal/command/alloc",
		"internal/app/repository/folder/internal/command/detach",
		"internal/app/repository/folder/internal/command/icon",
		"internal/app/repository/folder/internal/command/ignore",
		"internal/app/repository/folder/internal/command/owned",
		"internal/app/repository/folder/internal/command/owner",
		"internal/app/repository/folder/internal/command/place",
		"internal/app/repository/folder/internal/command/tree",
		"internal/app/repository/folder/internal/store/ledger",
		"internal/app/repository/folder/internal/store/record",
		"internal/app/repository/folder/internal/store/write",
		"internal/app/repository/operation/internal/command/dismiss",
		"internal/app/repository/operation/internal/command/finish",
		"internal/app/repository/operation/internal/command/intent",
		"internal/app/repository/operation/internal/command/lapse",
		"internal/app/repository/operation/internal/command/lease",
		"internal/app/repository/operation/internal/command/query",
		"internal/app/repository/operation/internal/command/start",
		"internal/app/repository/operation/internal/command/timer",
		"internal/app/repository/operation/internal/command/tx",
	}
}

func usecaseDirs() []string {
	return []string{
		"internal/app/flow/newthread",
		"internal/app/flow/structure",
		"internal/app/flow/extensionlife",
		"internal/app/flow/slot",
		"internal/app/flow/toolset",
		"internal/app/flow/delivery",
		"internal/app/flow/reconcile",
		"internal/app/usecase/space",
		"internal/app/usecase/folder",
		"internal/app/usecase/thread",
		"internal/app/usecase/provider",
		"internal/app/usecase/pairing",
		"internal/app/usecase/permission",
		"internal/app/usecase/extension",
		"internal/app/usecase/setting",
		"internal/app/usecase/operation",
		"internal/app/usecase/extension/contribution",
		"internal/app/usecase/extension/installation",
		"internal/app/usecase/extension/power",
		"internal/app/usecase/extension/slot",
		"internal/app/usecase/folder/arrangement",
		"internal/app/usecase/folder/reading",
		"internal/app/usecase/folder/writing",
		"internal/app/usecase/operation/controlling",
		"internal/app/usecase/operation/dismissal",
		"internal/app/usecase/operation/reading",
		"internal/app/usecase/pairing/internal/code",
		"internal/app/usecase/provider/catalog",
		"internal/app/usecase/provider/descriptor",
		"internal/app/usecase/provider/manifest",
		"internal/app/usecase/provider/selection",
		"internal/app/usecase/provider/slash",
		"internal/app/usecase/setting/reading",
		"internal/app/usecase/setting/writing",
		"internal/app/usecase/space/creation",
		"internal/app/usecase/space/editing",
		"internal/app/usecase/space/icon",
		"internal/app/usecase/space/reading",
		"internal/app/usecase/space/removal",
		"internal/app/usecase/thread/artifact",
		"internal/app/usecase/thread/attachment",
		"internal/app/usecase/thread/creation",
		"internal/app/usecase/thread/edit",
		"internal/app/usecase/thread/feed",
		"internal/app/usecase/thread/halt",
		"internal/app/usecase/thread/message",
		"internal/app/usecase/thread/read",
		"internal/app/usecase/thread/reply",
		"internal/app/usecase/thread/retry",
		"internal/app/usecase/thread/session",
		"internal/app/usecase/thread/structure",
		"internal/app/usecase/thread/surface",
		"internal/app/usecase/thread/upload",
		"internal/app/model/folderargument",
		"internal/app/model/settingdeclaration",
		"internal/app/model/spaceargument",
		"internal/app/model/threadargument",
		"internal/app/model/threadmapper",
	}
}

func accessDirs() []string {
	return []string{
		"internal/app/access/file",
		"internal/app/access/search",
		"internal/app/access/terminal",
		"internal/app/access/browser",
		"internal/app/access/lsp",
		"internal/app/access/document",
		"internal/app/access/mcp",
		"internal/app/access/hook",
		"internal/app/access/extui",
		"internal/app/access/decoration",
	}
}

func apiDirs() []string {
	return []string{
		"internal/api",
		"internal/api/route/resource/space",
		"internal/api/route/resource/folder",
		"internal/api/route/resource/thread",
		"internal/api/route/resource/provider",
		"internal/api/route/resource/pair",
		"internal/api/route/resource/client",
		"internal/api/route/resource/permission",
		"internal/api/route/resource/extension",
		"internal/api/route/resource/setting",
		"internal/api/route/resource/operation",
		"internal/api/route/response",
		"internal/api/route/capability/file",
		"internal/api/route/capability/search",
		"internal/api/route/capability/terminal",
		"internal/api/route/capability/browser",
		"internal/api/route/capability/lsp",
		"internal/api/route/capability/document",
		"internal/api/route/capability/runner",
		"internal/api/route/capability/relay",
		"internal/api/route/capability/ext",
		"internal/api/route/capability/slot",
		"internal/api/route/capability/decoration",
		"internal/api/route/system/hello",
		"internal/api/route/system/health",
		"internal/api/route/system/system",
		"internal/api/route/system/console",
		"internal/api/route/system/icon",
		"internal/api/route/system/catalogue",
		"internal/api/route/system/pprof",
		"internal/api/route/system/exposure",
		"internal/api/stream",
		"internal/api/hooklistener",
		"internal/api/middleware",
		"internal/api/middleware/auth",
		"internal/api/middleware/origin",
		"internal/api/middleware/idempotency",
		"internal/api/middleware/trace",
	}
}

func toolDirs() []string {
	return []string{
		"tests",
		"tests/flows",
		"tests/extkit",
		"tests/migration",
		"tools/witbind",
		"wit/crowbar-extension@1",
	}
}

func commandDirs() []string {
	return []string{
		"cmd/crowbar/client",
		"cmd/crowbar/descriptor",
		"cmd/crowbar/ext",
		"cmd/crowbar/ext/internal/output",
		"cmd/crowbar/ext/internal/transport",
		"cmd/crowbar/pair",
		"cmd/crowbar/paths",
		"cmd/crowbar/relay",
		"cmd/crowbar/serve",
		"cmd/crowbar/serve/internal/hook",
		"cmd/crowbar/serve/internal/hook/internal/clock",
		"cmd/crowbar/serve/internal/hook/internal/crash",
		"cmd/crowbar/serve/internal/hook/internal/exit",
		"cmd/crowbar/serve/internal/hook/internal/probe",
		"cmd/crowbar/serve/internal/hook/internal/proxy",
	}
}

func stackDirs() []string {
	return []string{
		"internal/internal/agent",
		"internal/internal/boot",
		"internal/internal/data",
		"internal/internal/engine",
		"internal/internal/event",
		"internal/internal/extension",
		"internal/internal/migrate",
		"internal/internal/migrate/internal/legacy",
		"internal/internal/migrate/internal/writer",
		"internal/internal/stack",
		"internal/internal/system",
		"internal/option",
	}
}

func witbindDirs() []string {
	return []string{
		"tools/witbind/internal/gen",
		"tools/witbind/internal/gen/abi",
		"tools/witbind/internal/gen/assemble",
		"tools/witbind/internal/gen/codec",
		"tools/witbind/internal/gen/collect",
		"tools/witbind/internal/gen/function",
		"tools/witbind/internal/gen/handle",
		"tools/witbind/internal/gen/host",
		"tools/witbind/internal/gen/layout",
		"tools/witbind/internal/gen/record",
		"tools/witbind/internal/gen/scalar",
		"tools/witbind/internal/gen/sequence",
		"tools/witbind/internal/gen/spec",
		"tools/witbind/internal/gen/typing",
		"tools/witbind/internal/gen/variant",
		"tools/witbind/internal/gen/world",
		"tools/witbind/internal/gen/writer",
		"tools/witbind/internal/wit",
		"tools/witbind/internal/wit/contract",
		"tools/witbind/internal/wit/fault",
		"tools/witbind/internal/wit/ident",
		"tools/witbind/internal/wit/kind",
		"tools/witbind/internal/wit/lex",
		"tools/witbind/internal/wit/model",
		"tools/witbind/internal/wit/order",
		"tools/witbind/internal/wit/parse",
		"tools/witbind/internal/wit/resolve",
	}
}

func Excluded() []string {
	return append([]string{
		"tests/flows",
		"internal/core/gateway/transport",
		"internal/testutil",
		"internal/testutil/migratetest",
	}, Vendored()...)
}

func Vendored() []string {
	return []string{"third_party/x-vt"}
}

func leaves() (dirs []string) {
	for _, root := range engineRoots() {
		dirs = append(dirs, root+"/port", root+"/internal/model")
	}
	return dirs
}

func generated() (dirs []string) {
	for _, name := range witPackages() {
		dirs = append(dirs, "internal/engine/extension/runtime/wit/"+name)
	}
	return dirs
}

func witPackages() []string {
	return []string{
		"abi", "calls", "constraints", "decorations", "events", "folders", "fs",
		"guest", "interop", "log", "migration", "net", "operations", "process",
		"random", "secret", "settings", "spaces", "storage", "threads", "types",
		"wallclock",
	}
}

func engineRoots() []string {
	return []string{
		"internal/engine/agent",
		"internal/engine/agent/descriptor",
		"internal/engine/extension",
		"internal/engine/extension/registry",
		"internal/engine/extension/runtime",
		"internal/engine/extension/broker",
		"internal/engine/workbench/file",
		"internal/engine/workbench/search",
		"internal/engine/workbench/terminal",
		"internal/engine/workbench/browser",
		"internal/engine/workbench/lsp",
		"internal/engine/mcp",
		"internal/engine/bus",
	}
}
