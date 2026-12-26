package treerule

import (
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/appdir"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/programdir"
)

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
		programdir.API(),
		programdir.Tool(),
		programdir.Command(),
		programdir.Stack(),
		programdir.Witbind(),
	)
}

func storageDirs() []string {
	return slices.Concat(
		appdir.Adapter(),
		appdir.Repository(),
		appdir.Flow(),
		appdir.Usecase(),
		appdir.Model(),
		appdir.Access(),
	)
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

func External() []string {
	return append([]string{
		"app/desktop/crates/gradient",
		"app/desktop/crates/themepicker",
	}, Vendored()...)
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
