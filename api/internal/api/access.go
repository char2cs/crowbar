package api

import (
	"github.com/char2cs/crowbar/api/internal/api/route/capability/decoration"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/document"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/relay"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/row"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/runner"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
	searchaccess "github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/reaper"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
)

type Access struct {
	FileViewer         fileaccess.Viewer
	FileMaker          fileaccess.Maker
	FileChanger        fileaccess.Changer
	SpaceFileViewer    fileaccess.Viewer
	SpaceFileMaker     fileaccess.Maker
	SpaceFileChanger   fileaccess.Changer
	RowFileViewer      fileaccess.Viewer
	RowFileMaker       fileaccess.Maker
	RowFileChanger     fileaccess.Changer
	Rows               row.Lookup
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
	DocumentReader     document.Reader
	DocumentWriter     document.Writer
	RunnerMCP          runner.MCP
	RunnerHooks        runner.Hooks
	Relay              relay.Access
	ExtensionFiles     ext.Files
	ExtensionActions   ext.Actions
	ExtensionStatuses  ext.Statuses
	Decorations        decoration.Snapshotter
	DocumentAdmitter   stream.DocAdmitter
}
