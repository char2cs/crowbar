package api

import (
	"github.com/char2cs/crowbar/api/internal/api/route/capability/slot"
	clientroute "github.com/char2cs/crowbar/api/internal/api/route/resource/client"
	operationroute "github.com/char2cs/crowbar/api/internal/api/route/resource/operation"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair"
	extensionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	folderusecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	permissionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	providerusecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	settingusecase "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
	spaceusecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
	threadusecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type UseCases struct {
	SpaceReader         spaceusecase.Reader
	SpaceCreator        spaceusecase.Creator
	SpaceEditor         spaceusecase.Editor
	SpaceIcons          spaceusecase.Icons
	SpaceRemover        spaceusecase.Remover
	SpaceDeletions      spaceusecase.Deletions
	Folders             folderusecase.Usecase
	Threads             threadusecase.Usecase
	Providers           providerusecase.Usecase
	PairCodes           pair.Codes
	Clients             clientroute.Roster
	Permissions         permissionusecase.Approvals
	ExtensionInstalls   extensionusecase.Installs
	ExtensionPower      extensionusecase.Power
	ExtensionReader     extensionusecase.Reader
	SettingReader       settingusecase.Reader
	SettingWriter       settingusecase.Writer
	OperationReader     operationroute.Reader
	OperationController operationroute.Controller
	OperationDismisser  operationroute.Dismisser
	Slots               slot.Reader
}
