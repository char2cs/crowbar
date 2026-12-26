package treerule

import (
	"slices"
)

func engineDirs() []string {
	return slices.Concat(engineAgentDirs(), engineAgentDescriptorDirs(), engineAgentModelDirs(), engineAgentPortDirs(), engineAgentRecordDirs(), engineAgentServiceDirs(), engineAgentGraphDirs(), engineAgentSnapshotDirs(), engineAgentThreadDirs(), engineAgentTranscriptDirs(), engineExtensionDirs(), engineBusDirs(), engineMcpDirs(), engineWorkbenchBrowserDirs(), engineWorkbenchFileDirs(), engineWorkbenchSearchDirs(), engineWorkbenchLspDirs(), engineWorkbenchTerminalDirs())
}

func engineBusDirs() []string {
	return []string{
		"internal/engine/bus",
		"internal/engine/bus/internal/cursor",
		"internal/engine/bus/internal/deadletter",
		"internal/engine/bus/internal/fanout",
		"internal/engine/bus/internal/log",
		"internal/engine/bus/internal/outbox",
		"internal/engine/bus/internal/page",
		"internal/engine/bus/internal/partition",
		"internal/engine/bus/internal/partition/internal/queue",
		"internal/engine/bus/internal/signal",
		"internal/engine/bus/internal/track",
		"internal/engine/bus/port",
	}
}

func engineMcpDirs() []string {
	return []string{
		"internal/engine/mcp",
		"internal/engine/mcp/internal/call",
		"internal/engine/mcp/internal/dispatch",
		"internal/engine/mcp/internal/image",
		"internal/engine/mcp/internal/listing",
		"internal/engine/mcp/internal/protocol",
		"internal/engine/mcp/internal/result",
	}
}

func engineWorkbenchBrowserDirs() []string {
	return []string{
		"internal/engine/workbench/browser",
		"internal/engine/workbench/browser/internal/contract",
		"internal/engine/workbench/browser/internal/hub",
	}
}

func engineWorkbenchFileDirs() []string {
	return []string{
		"internal/engine/workbench/file",
		"internal/engine/workbench/file/internal/content",
		"internal/engine/workbench/file/internal/ignore",
		"internal/engine/workbench/file/internal/model",
		"internal/engine/workbench/file/internal/mutate",
		"internal/engine/workbench/file/internal/safepath",
		"internal/engine/workbench/file/internal/sink",
		"internal/engine/workbench/file/internal/tree",
		"internal/engine/workbench/file/internal/watch",
		"internal/engine/workbench/file/internal/watch/follow",
		"internal/engine/workbench/file/internal/watch/internal/backend",
		"internal/engine/workbench/file/internal/watch/internal/backend/fsevent",
		"internal/engine/workbench/file/internal/watch/internal/backend/notify",
		"internal/engine/workbench/file/internal/watch/internal/owner",
		"internal/engine/workbench/file/internal/watch/internal/stream",
		"internal/engine/workbench/file/internal/watch/internal/subtree",
		"internal/engine/workbench/file/internal/watch/registry",
	}
}

func engineWorkbenchSearchDirs() []string {
	return []string{
		"internal/engine/workbench/search",
		"internal/engine/workbench/search/internal/match",
		"internal/engine/workbench/search/internal/replace",
		"internal/engine/workbench/search/internal/walk",
	}
}

func engineWorkbenchLspDirs() []string {
	return []string{
		"internal/engine/workbench/lsp",
		"internal/engine/workbench/lsp/internal/convert",
		"internal/engine/workbench/lsp/internal/convert/client",
		"internal/engine/workbench/lsp/internal/convert/fileuri",
		"internal/engine/workbench/lsp/internal/convert/inbound",
		"internal/engine/workbench/lsp/internal/convert/wire",
		"internal/engine/workbench/lsp/internal/diagnostic",
		"internal/engine/workbench/lsp/internal/host",
		"internal/engine/workbench/lsp/internal/launch",
		"internal/engine/workbench/lsp/internal/pool",
		"internal/engine/workbench/lsp/internal/registry",
		"internal/engine/workbench/lsp/internal/request",
		"internal/engine/workbench/lsp/internal/semtok",
		"internal/engine/workbench/lsp/internal/semtok/internal/shape",
		"internal/engine/workbench/lsp/internal/semtok/internal/wire",
		"internal/engine/workbench/lsp/internal/server",
		"internal/engine/workbench/lsp/internal/server/internal/capability",
		"internal/engine/workbench/lsp/internal/server/internal/protocol",
		"internal/engine/workbench/lsp/internal/server/internal/transport",
	}
}

func engineWorkbenchTerminalDirs() []string {
	return []string{
		"internal/engine/workbench/terminal",
		"internal/engine/workbench/terminal/internal/birth",
		"internal/engine/workbench/terminal/internal/catalog",
		"internal/engine/workbench/terminal/internal/frame",
		"internal/engine/workbench/terminal/internal/palette",
		"internal/engine/workbench/terminal/internal/renderer",
		"internal/engine/workbench/terminal/internal/renderer/diff",
		"internal/engine/workbench/terminal/internal/renderer/serialize",
		"internal/engine/workbench/terminal/internal/screen",
		"internal/engine/workbench/terminal/internal/screen/capability",
		"internal/engine/workbench/terminal/internal/screen/decmode",
		"internal/engine/workbench/terminal/internal/screen/emulator",
		"internal/engine/workbench/terminal/internal/screen/emulator/grid",
		"internal/engine/workbench/terminal/internal/screen/escape",
		"internal/engine/workbench/terminal/internal/screen/line",
		"internal/engine/workbench/terminal/internal/screen/sequence",
		"internal/engine/workbench/terminal/internal/screen/vtscreen",
		"internal/engine/workbench/terminal/internal/session",
		"internal/engine/workbench/terminal/internal/session/ceiling",
		"internal/engine/workbench/terminal/internal/session/entry",
		"internal/engine/workbench/terminal/internal/session/lifecycle",
		"internal/engine/workbench/terminal/internal/session/persist",
		"internal/engine/workbench/terminal/internal/session/tty",
		"internal/engine/workbench/terminal/internal/spec",
		"internal/engine/workbench/terminal/internal/stream",
		"internal/engine/workbench/terminal/store",
		"internal/engine/workbench/terminal/store/profile",
		"internal/engine/workbench/terminal/store/session",
		"internal/engine/workbench/terminal/store/theme",
		"internal/engine/workbench/terminal/wire",
	}
}
