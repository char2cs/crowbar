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
		"internal/adapter/extension/blob",
		"internal/adapter/extension/document",
		"internal/adapter/extension/entry",
		"internal/adapter/log/internal/table",
		"internal/adapter/migration/internal/catalog",
		"internal/adapter/migration/internal/chatledger",
		"internal/adapter/migration/internal/chatledger/convert",
		"internal/adapter/migration/internal/chatledger/convert/group",
		"internal/adapter/migration/internal/chatledger/read",
		"internal/adapter/migration/internal/chatledger/run",
		"internal/adapter/migration/internal/chatledger/run/ledgerwrite",
		"internal/adapter/migration/internal/drop",
		"internal/adapter/migration/internal/handoff",
		"internal/adapter/migration/internal/handoff/scan",
		"internal/adapter/migration/internal/legacyhome",
		"internal/adapter/migration/internal/legacyhome/placementlog",
		"internal/adapter/migration/internal/owneronly",
		"internal/adapter/migration/internal/placement",
		"internal/adapter/migration/internal/placement/folderplan",
		"internal/adapter/migration/internal/placement/folderplan/folder",
		"internal/adapter/migration/internal/placement/folderplan/pendingplan",
		"internal/adapter/migration/internal/placement/folderplan/pendingplan/pending",
		"internal/adapter/migration/internal/placement/folderplan/thread",
		"internal/adapter/migration/internal/placement/folderplan/thread/move",
		"internal/adapter/migration/internal/placement/space",
		"internal/adapter/migration/internal/retirelegacy",
		"internal/adapter/migration/internal/splitviewdb",
		"internal/adapter/migration/internal/splitviewdb/model",
		"internal/adapter/migration/internal/terminal",
		"internal/adapter/migration/internal/threaddata",
		"internal/adapter/store/idempotency",
		"internal/adapter/store/ledger/internal/index",
		"internal/adapter/store/ledger/internal/retention",
		"internal/adapter/store/legacy",
		"internal/adapter/store/legacy/chatdb",
		"internal/adapter/store/legacy/chatdb/chat",
		"internal/adapter/store/legacy/chatdb/chat/dialogue",
		"internal/adapter/store/legacy/chatdb/chat/table",
		"internal/adapter/store/legacy/chatdb/chat/turn",
		"internal/adapter/store/legacy/chatimport",
		"internal/adapter/store/legacy/entitycount",
		"internal/adapter/store/legacy/handoffrecord",
		"internal/adapter/store/legacy/location",
		"internal/adapter/store/legacy/movestate",
		"internal/adapter/store/legacy/operation",
		"internal/adapter/store/legacy/ownership",
		"internal/adapter/store/legacy/tree",
		"internal/adapter/store/legacy/tree/snapshot",
		"internal/adapter/store/legacy/tree/snapshot/classifier",
		"internal/adapter/store/legacy/tree/snapshot/parent",
		"internal/adapter/store/sqlite/dbfile",
		"internal/adapter/store/sqlite/gormstore",
		"internal/adapter/store/sqlite/internal/hook",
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
		"internal/api/route/resource/extension/internal/installation",
		"internal/api/route/resource/folder/internal/creation",
		"internal/api/route/resource/folder/internal/editing",
		"internal/api/route/resource/folder/internal/tree",
		"internal/api/route/resource/operation/internal/cancellation",
		"internal/api/route/resource/operation/internal/dismissal",
		"internal/api/route/resource/pair/internal/limiter",
		"internal/api/route/resource/provider/internal/descriptor",
		"internal/api/route/resource/provider/internal/level",
		"internal/api/route/resource/provider/internal/manifest",
		"internal/api/route/resource/setting/internal/writing",
		"internal/api/route/resource/space/internal/creation",
		"internal/api/route/resource/space/internal/editing",
		"internal/api/route/resource/space/internal/icon",
		"internal/api/route/resource/space/internal/picture",
		"internal/api/route/resource/thread/internal/attachment",
		"internal/api/route/resource/thread/internal/attachment/chunk",
		"internal/api/route/resource/thread/internal/feed",
		"internal/api/route/resource/thread/internal/feed/signal",
		"internal/api/route/resource/thread/internal/record",
		"internal/api/route/resource/thread/internal/record/attribute",
		"internal/api/route/resource/thread/internal/record/placement",
		"internal/api/route/resource/thread/internal/run",
		"internal/api/route/resource/thread/internal/run/halt",
		"internal/api/route/resource/thread/internal/run/prompt",
		"internal/api/route/resource/thread/internal/scope",
		"internal/api/route/response/untrusted",
		"internal/api/stream/internal/hub",
		"internal/api/stream/internal/presence",
		"internal/api/stream/internal/presence/refcount",
		"internal/api/stream/internal/presence/viewer",
		"internal/api/stream/internal/subscription",
		"internal/api/stream/internal/subscription/filter",
		"internal/api/stream/internal/subscription/follow",
		"internal/api/stream/internal/subscription/join",
		"internal/api/stream/internal/topic",
		"internal/api/stream/internal/topic/doc",
		"internal/api/stream/internal/topic/file",
		"internal/api/stream/internal/topic/lsp",
		"internal/api/stream/internal/topic/operation",
		"internal/api/stream/internal/topic/roster",
		"internal/api/stream/internal/topic/space",
		"internal/api/stream/internal/topic/thread",
		"internal/api/stream/internal/transport",
		"internal/api/stream/internal/transport/connection",
		"internal/api/stream/internal/transport/keepalive",
		"internal/api/stream/internal/transport/upgrade",
		"internal/api/middleware/idempotency/internal/capture",
		"internal/api/middleware/idempotency/internal/flight",
		"internal/api/middleware/paired",
		"internal/api/middleware/timing",
		"internal/api/route/capability/document/internal/view",
		"internal/api/route/capability/ext/internal/action",
		"internal/api/route/capability/file/internal/change",
		"internal/api/route/capability/lsp/internal/command",
		"internal/api/route/capability/lsp/internal/navigation",
		"internal/api/route/capability/lsp/internal/request",
		"internal/api/route/capability/lsp/internal/session",
		"internal/api/route/capability/runner/internal/mcp",
		"internal/api/route/capability/terminal/internal/profile",
	}
}

func toolDirs() []string {
	return []string{
		"tests",
		"tests/flows",
		"tests/extkit",
		"tests/migration",
		"tests/migration/corpus",
		"tests/migration/corpus/database",
		"tests/migration/corpus/internal",
		"tests/migration/corpus/internal/draft",
		"tests/migration/corpus/internal/history",
		"tests/migration/corpus/internal/record",
		"tests/migration/corpus/internal/scenario",
		"tests/migration/corpus/internal/space",
		"tests/migration/corpus/internal/store",
		"tests/migration/corpus/internal/tally",
		"tests/migration/corpus/plan",
		"tests/migration/corpus/probe",
		"tests/migration/destination",
		"tests/migration/foldercorpus",
		"tests/migration/handoffcorpus",
		"tests/migration/ledgercorpus",
		"tests/migration/legacy",
		"tests/migration/legacy/agent",
		"tests/migration/legacy/operation",
		"tests/migration/legacy/terminal",
		"tests/migration/legacy/thread",
		"tests/migration/legacy/tree",
		"tests/migration/realcopy",
		"tests/migration/realcopy/internal",
		"tests/migration/realcopy/internal/guard",
		"tests/migration/spacecorpus",
		"tests/migration/threadcorpus",
		"tests/migration/viewhome",
		"tests/migration/world",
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
