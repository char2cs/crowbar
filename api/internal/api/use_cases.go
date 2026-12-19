package api

import (
	"github.com/char2cs/crowbar/api/internal/api/route/capability/slot"
	clientroute "github.com/char2cs/crowbar/api/internal/api/route/resource/client"
	operationroute "github.com/char2cs/crowbar/api/internal/api/route/resource/operation"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/install"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
	folderusecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	permissionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	providerusecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/write"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/create"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/edit"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	spaceread "github.com/char2cs/crowbar/api/internal/app/usecase/space/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/remove"
	threadusecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type UseCases struct {
	SpaceReader         spaceread.Reader
	SpaceCreator        create.Creator
	SpaceEditor         edit.Editor
	SpaceIcons          icon.Icons
	SpaceRemover        remove.Remover
	SpaceDeletions      spaceread.Deletions
	Folders             folderusecase.Usecase
	Threads             threadusecase.Usecase
	Providers           providerusecase.Usecase
	PairCodes           pair.Codes
	Clients             clientroute.Roster
	Permissions         permissionusecase.Approvals
	ExtensionInstalls   install.Installs
	ExtensionPower      power.Power
	ExtensionReader     contribution.Reader
	SettingReader       read.Reader
	SettingWriter       write.Writer
	OperationReader     operationroute.Reader
	OperationController operationroute.Controller
	OperationDismisser  operationroute.Dismisser
	Slots               slot.Reader
}
