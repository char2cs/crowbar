package api

import (
	"github.com/char2cs/crowbar/api/internal/api/route/capability/decoration"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/document"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/relay"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/runner"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	searchaccess "github.com/char2cs/crowbar/api/internal/app/access/search"
	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

type Access struct {
	FileViewer         fileaccess.Viewer
	FileMaker          fileaccess.Maker
	FileChanger        fileaccess.Changer
	SpaceFileViewer    fileaccess.Viewer
	SpaceFileMaker     fileaccess.Maker
	SpaceFileChanger   fileaccess.Changer
	Search             searchaccess.Access
	TerminalLauncher   terminalaccess.Launcher
	TerminalRoster     terminalaccess.Roster
	TerminalReaper     terminalaccess.Reaper
	TerminalAttachment terminalaccess.Attachment
	TerminalTheme      terminalaccess.Theme
	TerminalProfiles   terminalaccess.Profiles
	TerminalEditor     terminalaccess.ProfileEditor
	Browser            browseraccess.Access
	LSPAssistant       lspaccess.Assistant
	LSPNavigator       lspaccess.Navigator
	LSPActions         lspaccess.Actions
	LSPOutline         lspaccess.Outline
	LSPCommander       lspaccess.Commander
	LSPOpener          lspaccess.Opener
	LSPObserver        lspaccess.Observer
	LSPLifecycle       lspaccess.Lifecycle
	DocumentReader     document.Reader
	DocumentWriter     document.Writer
	RunnerMCP          runner.MCP
	RunnerHooks        runner.Hooks
	RunnerAnswers      runner.Answers
	Relay              relay.Access
	ExtensionFiles     ext.Files
	ExtensionActions   ext.Actions
	ExtensionStatuses  ext.Statuses
	Decorations        decoration.Snapshotter
	DocumentAdmitter   stream.SourceDocAdmitter
}
