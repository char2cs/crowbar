package api

import (
	"github.com/char2cs/crowbar/api/internal/api/route/capability/slot"
	clientroute "github.com/char2cs/crowbar/api/internal/api/route/resource/client"
	operationroute "github.com/char2cs/crowbar/api/internal/api/route/resource/operation"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
	folderusecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	permissionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	providerusecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	spaceread "github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/removal"
	threadusecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type UseCases struct {
	SpaceReader         spaceread.Reader
	SpaceCreator        creation.Creator
	SpaceEditor         editing.Editor
	SpaceIcons          icon.Icons
	SpaceRemover        removal.Remover
	SpaceDeletions      spaceread.Deletions
	Folders             folderusecase.Usecase
	Threads             threadusecase.Usecase
	Providers           providerusecase.Usecase
	PairCodes           pair.Codes
	Clients             clientroute.Roster
	Permissions         permissionusecase.Approvals
	ExtensionInstalls   installation.Installs
	ExtensionPower      power.Power
	ExtensionReader     contribution.Reader
	SettingReader       reading.Reader
	SettingWriter       writing.Writer
	OperationReader     operationroute.Reader
	OperationController operationroute.Controller
	OperationDismisser  operationroute.Dismisser
	Slots               slot.Reader
}
