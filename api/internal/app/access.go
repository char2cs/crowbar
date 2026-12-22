package app

import (
	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
	decorationaccess "github.com/char2cs/crowbar/api/internal/app/access/decoration"
	documentaccess "github.com/char2cs/crowbar/api/internal/app/access/document"
	extuiaccess "github.com/char2cs/crowbar/api/internal/app/access/extui"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
	hookaccess "github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
	searchaccess "github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/reaper"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Access struct {
	FileViewer         fileaccess.Viewer
	FileMaker          fileaccess.Maker
	FileChanger        fileaccess.Changer
	SpaceFileViewer    fileaccess.Viewer
	SpaceFileMaker     fileaccess.Maker
	SpaceFileChanger   fileaccess.Changer
	Search             searchaccess.Access
	TerminalLauncher   launcher.Launcher
	TerminalRoster     roster.Roster
	TerminalReaper     reaper.Reaper
	TerminalAttachment attachment.Attachment
	TerminalTheme      theme.Theme
	TerminalProfiles   profile.Profiles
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
	RunnerMCP          *mcpaccess.Dispatch
	RunnerHooks        hookaccess.Access
	RunnerAnswers      hookaccess.Access
	Relay              *mcpaccess.Dispatch
	ExtensionFiles     *extuiaccess.Access
	ExtensionActions   *extuiaccess.Access
	ExtensionStatuses  interface {
		Status(
			id extension.ID,
		) (
			extension.Status,
			error,
		)
	}
	Decorations      decorationaccess.Access
	DocumentAdmitter documentaccess.Access
}
