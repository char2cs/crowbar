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
	"github.com/char2cs/crowbar/api/internal/domain"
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
	DocumentReader     *documentaccess.Service
	DocumentWriter     *documentaccess.Service
	RunnerMCP          *mcpaccess.Dispatch
	RunnerHooks        *hookaccess.Access
	RunnerAnswers      *hookaccess.Access
	Relay              *mcpaccess.Dispatch
	ExtensionFiles     *extuiaccess.Access
	ExtensionActions   *extuiaccess.Access
	ExtensionStatuses  interface {
		Status(
			id domain.ExtensionID,
		) (
			domain.ExtensionStatus,
			error,
		)
	}
	Decorations      *decorationaccess.Access
	DocumentAdmitter *documentaccess.Service
}
