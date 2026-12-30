package app

import (
	"context"

	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
	"github.com/char2cs/crowbar/api/internal/app/access/chatdir"
	decorationaccess "github.com/char2cs/crowbar/api/internal/app/access/decoration"
	documentaccess "github.com/char2cs/crowbar/api/internal/app/access/document"
	extuiaccess "github.com/char2cs/crowbar/api/internal/app/access/extui"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
	hookaccess "github.com/char2cs/crowbar/api/internal/app/access/hook"
	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
	searchaccess "github.com/char2cs/crowbar/api/internal/app/access/search"
	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/reaper"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
	"github.com/char2cs/crowbar/api/internal/app/flowset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

type Access struct {
	FileViewer       fileaccess.Viewer
	FileMaker        fileaccess.Maker
	FileChanger      fileaccess.Changer
	SpaceFileViewer  fileaccess.Viewer
	SpaceFileMaker   fileaccess.Maker
	SpaceFileChanger fileaccess.Changer
	RowFileViewer    fileaccess.Viewer
	RowFileMaker     fileaccess.Maker
	RowFileChanger   fileaccess.Changer
	Rows             interface {
		RowSpace(
			ctx context.Context,
			folderID string,
		) (
			string,
			error,
		)
	}
	Search             searchaccess.Access
	TerminalLauncher   launcher.Launcher
	TerminalRoster     roster.Roster
	TerminalReaper     reaper.Reaper
	TerminalAttachment attachment.Attachment
	TerminalTheme      theme.Theme
	TerminalProfiles   profile.Lister
	TerminalEditor     profile.Editor
	Browser            browseraccess.Access
	LSPAssistant       assistance.Assistant
	LSPNavigator       navigation.Navigator
	LSPActions         assistance.Actions
	LSPOutline         navigation.Outline
	LSPCommander       server.Commander
	LSPOpener          tracking.Opener
	LSPObserver        tracking.Observer
	LSPLifecycle       server.Lifecycle
	DocumentReader     documentaccess.Access
	DocumentWriter     documentaccess.Access
	RunnerMCP          mcpaccess.Access
	RunnerHooks        hookaccess.Access
	Relay              mcpaccess.Access
	ExtensionFiles     extuiaccess.Access
	ExtensionActions   extuiaccess.Access
	ExtensionStatuses  Statuses
	Decorations        decorationaccess.Access
	DocumentAdmitter   documentaccess.Access
}

func newAccess(
	in Inputs,
	flows *flowset.Flows,
) (
	access Access,
	starts []func(ctx context.Context) error,
	report func(ctx context.Context),
) {
	files := access.addFiles(in)
	access.addWorkbench(in)
	notices, report := access.addRunner(in)
	access.addExtensions(in, flows)
	return access, append([]func(ctx context.Context) error{notices}, files...), report
}

func (a *Access) addFiles(
	in Inputs,
) (
	starts []func(ctx context.Context) error,
) {
	repos := in.Repositories
	bench := in.Engines.Workbench
	constraints := view.NewFolderConstraints(in.Engines.Extensions.View)
	chats := in.Engines.Agents.Background
	folders := chatdir.NewFolders(repos.Folder.Access.Folders, chats)
	threads := fileaccess.New(folders, constraints, bench.File, bench.File, bench.File, bench.File)
	spaces := fileaccess.NewSpace(folders, constraints, bench.File, bench.File, bench.File, bench.File)
	rows := fileaccess.NewRow(repos.Folder.Access.Folders, folders, constraints, bench.File, bench.File, bench.File, bench.File)
	for _, files := range []fileaccess.Access{threads, spaces, rows} {
		starts = append(starts, func(ctx context.Context) error {
			return files.Start(ctx, in.Engines.Bus)
		})
	}
	a.FileViewer, a.FileMaker, a.FileChanger = threads, threads, threads
	a.SpaceFileViewer, a.SpaceFileMaker, a.SpaceFileChanger = spaces, spaces, spaces
	a.RowFileViewer, a.RowFileMaker, a.RowFileChanger = rows, rows, rows
	a.Search = searchaccess.New(folders, constraints, file.NewMatchers(), bench.Search)
	documents := documentaccess.New(chatdir.NewDocuments(repos.Folder.Access.Documents, chats), constraints, bench.File, bench.File, repos.Space.Reader, in.StateRoot)
	a.DocumentReader, a.DocumentWriter, a.DocumentAdmitter = documents, documents, documents
	return starts
}

func (a *Access) addWorkbench(
	in Inputs,
) {
	bench := in.Engines.Workbench
	placement := chatdir.NewTerminal(in.Repositories.Folder.Access.Terminal, in.Engines.Agents.Background)
	a.Rows = in.Repositories.Folder.Access.Terminal
	terminal := terminalaccess.New(bench.Terminal, bench.Terminal, bench.Terminal, bench.Terminal, bench.Terminal, bench.Terminal, bench.Terminal, placement)
	a.TerminalLauncher, a.TerminalRoster, a.TerminalReaper = terminal.Launcher, terminal.Roster, terminal.Reaper
	a.TerminalAttachment, a.TerminalTheme = terminal.Attachment, terminal.Theme
	a.TerminalProfiles, a.TerminalEditor = terminal.Profiles, terminal.Editor
	a.Browser = browseraccess.New(bench.Browser)
	threads := in.Engines.Agents.ThreadReader
	servers := lspaccess.New(bench.LSP, bench.LSP, bench.LSP, bench.LSP, threads)
	a.LSPAssistant, a.LSPActions = servers.Assistant, servers.Actions
	a.LSPNavigator, a.LSPOutline = servers.Navigator, servers.Outline
	a.LSPCommander, a.LSPLifecycle = servers.Commander, servers.Lifecycle
	a.LSPOpener, a.LSPObserver = servers.Opener, servers.Observer
}

func (a *Access) addRunner(
	in Inputs,
) (
	start func(ctx context.Context) error,
	report func(ctx context.Context),
) {
	agents := in.Engines.Agents
	repos := in.Repositories
	core := mcpaccess.NewCoreTools(in.Engines.Workbench.Browser, agents.ThreadEditor, agents.ChatReader, agents.ChatReader, repos.Folder)
	dispatch := mcpaccess.New(in.Engines.MCP, agents.Runners, repos.Folder, repos.Space.Reader, in.Toolset, core,
		registry.NewCallDirectory(in.Registry), in.Engines.Extensions.Tool, in.Identifiers, in.Engines.Bus)
	a.RunnerMCP, a.Relay = dispatch, dispatch
	a.RunnerHooks = hookaccess.New(agents.Runners)
	return dispatch.Start, core.LogUsage
}

func (a *Access) addExtensions(
	in Inputs,
	flows *flowset.Flows,
) {
	host := in.Engines.Extensions
	ui := extuiaccess.New(host.Decision, host.Action, host.Display, in.Repositories.Space.Reader, in.Repositories.Folder, flows.Reconcile.Removals)
	a.ExtensionFiles, a.ExtensionActions = ui, ui
	a.ExtensionStatuses = view.NewStatuses(host.Registry)
	a.Decorations = decorationaccess.New(host.View)
}
