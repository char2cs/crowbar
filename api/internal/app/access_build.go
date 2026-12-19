package app

import (
	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
	decorationaccess "github.com/char2cs/crowbar/api/internal/app/access/decoration"
	documentaccess "github.com/char2cs/crowbar/api/internal/app/access/document"
	extuiaccess "github.com/char2cs/crowbar/api/internal/app/access/extui"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
	hookaccess "github.com/char2cs/crowbar/api/internal/app/access/hook"
	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
	searchaccess "github.com/char2cs/crowbar/api/internal/app/access/search"
	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	folderaccess "github.com/char2cs/crowbar/api/internal/app/repository/folder/access"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

func newAccess(
	in Inputs,
	holds extuiaccess.Holds,
) (
	access Access,
) {
	access.addFiles(in)
	access.addWorkbench(in)
	access.addRunner(in)
	access.addExtensions(in, holds)
	return access
}

func (a *Access) addFiles(
	in Inputs,
) {
	repos := in.Repositories
	bench := in.Engines.Workbench
	constraints := view.NewFolderConstraints(in.Engines.Extensions.Constraints)
	folders := folderaccess.NewFolders(repos.Folder, repos.SpaceReader)
	threads := fileaccess.New(folders, constraints, bench.File, bench.File, bench.File, bench.File)
	spaces := fileaccess.NewSpace(folders, constraints, bench.File, bench.File, bench.File, bench.File)
	a.FileViewer, a.FileMaker, a.FileChanger = threads, threads, threads
	a.SpaceFileViewer, a.SpaceFileMaker, a.SpaceFileChanger = spaces, spaces, spaces
	a.Search = searchaccess.New(folders, constraints, file.NewMatchers(), bench.Search)
	documents := documentaccess.New(folderaccess.NewDocuments(repos.Folder, repos.SpaceReader), constraints, bench.File, bench.File, in.StateRoot)
	a.DocumentReader, a.DocumentWriter, a.DocumentAdmitter = documents, documents, documents
}

func (a *Access) addWorkbench(
	in Inputs,
) {
	bench := in.Engines.Workbench
	placement := folderaccess.NewTerminal(in.Repositories.Folder, in.Repositories.SpaceReader)
	a.TerminalLauncher = terminalaccess.NewLauncher(bench.Terminal, placement)
	a.TerminalRoster = terminalaccess.NewRoster(bench.Terminal)
	a.TerminalReaper = terminalaccess.NewReaper(bench.Terminal)
	a.TerminalAttachment = terminalaccess.NewAttachment(bench.Terminal)
	a.TerminalTheme = terminalaccess.NewTheme(bench.Terminal)
	a.TerminalProfiles = terminalaccess.NewProfiles(bench.Terminal)
	a.TerminalEditor = terminalaccess.NewProfileEditor(bench.Terminal)
	a.Browser = browseraccess.New(bench.Browser)
	threads := in.Engines.Agents.Threads()
	a.LSPAssistant = lspaccess.NewAssistant(bench.LSP, threads)
	a.LSPNavigator = lspaccess.NewNavigator(bench.LSP, threads)
	a.LSPActions = lspaccess.NewActions(bench.LSP, threads)
	a.LSPOutline = lspaccess.NewOutline(bench.LSP, threads)
	a.LSPCommander = lspaccess.NewCommander(bench.LSP, threads)
	a.LSPOpener = lspaccess.NewOpener(bench.LSP, threads)
	a.LSPObserver = lspaccess.NewObserver(bench.LSP, threads)
	a.LSPLifecycle = lspaccess.NewLifecycle(bench.LSP, threads)
}

func (a *Access) addRunner(
	in Inputs,
) {
	agents := in.Engines.Agents
	repos := in.Repositories
	core := mcpaccess.NewCoreTools(
		mcpaccess.NewBrowserTools(in.Engines.Workbench.Browser),
		mcpaccess.NewCore(agents.Threads(), agents.ChatReader(), agents.ChatReader(), repos.Folder, mcpaccess.NewCoreMetrics()),
	)
	dispatch := mcpaccess.New(in.Engines.MCP, agents.Runners(), repos.Folder, repos.SpaceReader, in.Toolset, core,
		registry.NewCallDirectory(in.Registry), in.Engines.Extensions, in.Identifiers, in.Engines.Bus)
	a.RunnerMCP, a.Relay = dispatch, dispatch
	hooks := hookaccess.New(agents.Runners(), agents.Runners())
	a.RunnerHooks, a.RunnerAnswers = hooks, hooks
}

func (a *Access) addExtensions(
	in Inputs,
	holds extuiaccess.Holds,
) {
	host := in.Engines.Extensions
	ui := extuiaccess.New(host, host, host, in.Repositories.SpaceReader, in.Repositories.Folder, holds)
	a.ExtensionFiles, a.ExtensionActions = ui, ui
	a.ExtensionStatuses = view.NewStatuses(host.Status)
	a.Decorations = decorationaccess.New(host)
}
