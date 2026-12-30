package internal

import (
	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/app"
)

func apiUseCases(
	u app.Usecases,
) crowbarapi.UseCases {
	return crowbarapi.UseCases{
		SpaceReader:         u.SpaceReader,
		SpaceCreator:        u.SpaceCreator,
		SpaceEditor:         u.SpaceEditor,
		SpaceIcons:          u.SpaceIcons,
		SpaceRemover:        u.SpaceRemover,
		SpaceDeletions:      u.SpaceDeletions,
		Folders:             u.Folders,
		Threads:             u.Threads,
		Providers:           u.Providers,
		PairCodes:           u.PairCodes,
		Clients:             u.Clients,
		Permissions:         u.Permissions,
		ExtensionInstalls:   u.ExtensionInstalls,
		ExtensionPower:      u.ExtensionPower,
		ExtensionReader:     u.ExtensionReader,
		SettingReader:       u.SettingReader,
		SettingWriter:       u.SettingWriter,
		OperationReader:     u.OperationReader,
		OperationController: u.OperationController,
		OperationDismisser:  u.OperationDismisser,
		Slots:               u.Slots,
	}
}

func apiAccess(
	a app.Access,
) crowbarapi.Access {
	return crowbarapi.Access{
		FileViewer:         a.FileViewer,
		FileMaker:          a.FileMaker,
		FileChanger:        a.FileChanger,
		SpaceFileViewer:    a.SpaceFileViewer,
		SpaceFileMaker:     a.SpaceFileMaker,
		SpaceFileChanger:   a.SpaceFileChanger,
		RowFileViewer:      a.RowFileViewer,
		RowFileMaker:       a.RowFileMaker,
		RowFileChanger:     a.RowFileChanger,
		Rows:               a.Rows,
		Search:             a.Search,
		TerminalLauncher:   a.TerminalLauncher,
		TerminalRoster:     a.TerminalRoster,
		TerminalReaper:     a.TerminalReaper,
		TerminalAttachment: a.TerminalAttachment,
		TerminalTheme:      a.TerminalTheme,
		TerminalProfiles:   a.TerminalProfiles,
		TerminalEditor:     a.TerminalEditor,
		Browser:            a.Browser,
		LSPAssistant:       a.LSPAssistant,
		LSPNavigator:       a.LSPNavigator,
		LSPActions:         a.LSPActions,
		LSPOutline:         a.LSPOutline,
		LSPCommander:       a.LSPCommander,
		LSPOpener:          a.LSPOpener,
		LSPObserver:        a.LSPObserver,
		LSPLifecycle:       a.LSPLifecycle,
		DocumentReader:     a.DocumentReader,
		DocumentWriter:     a.DocumentWriter,
		RunnerMCP:          a.RunnerMCP,
		RunnerHooks:        a.RunnerHooks,
		Relay:              a.Relay,
		ExtensionFiles:     a.ExtensionFiles,
		ExtensionActions:   a.ExtensionActions,
		ExtensionStatuses:  a.ExtensionStatuses,
		Decorations:        a.Decorations,
		DocumentAdmitter:   a.DocumentAdmitter,
	}
}
