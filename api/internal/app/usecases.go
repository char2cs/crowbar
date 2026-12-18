package app

import (
	"fmt"

	extensionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/install"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/slot"
	folderusecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	operationusecase "github.com/char2cs/crowbar/api/internal/app/usecase/operation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/control"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/read"
	pairingusecase "github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
	permissionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	providerusecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	settingusecase "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
	settingread "github.com/char2cs/crowbar/api/internal/app/usecase/setting/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/write"
	spaceusecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/create"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/edit"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	spaceread "github.com/char2cs/crowbar/api/internal/app/usecase/space/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/remove"
	threadusecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type Usecases struct {
	SpaceReader         spaceread.Reader
	SpaceCreator        create.Creator
	SpaceEditor         edit.Editor
	SpaceIcons          icon.Icons
	SpaceRemover        remove.Remover
	SpaceDeletions      spaceread.Deletions
	Folders             folderusecase.Usecase
	Threads             threadusecase.Usecase
	Providers           providerusecase.Usecase
	PairCodes           pairingusecase.Codes
	Clients             pairingusecase.Clients
	Permissions         permissionusecase.Approvals
	ExtensionInstalls   install.Installs
	ExtensionPower      power.Power
	ExtensionReader     contribution.Reader
	SettingReader       settingread.Reader
	SettingWriter       write.Writer
	OperationReader     read.Reader
	OperationController control.Controller
	OperationDismisser  dismiss.Dismisser
	Slots               slot.Slots
}

func newUsecases(
	in Inputs,
	flows *Flows,
) (
	cases Usecases,
	err error,
) {
	repos := in.Repositories
	host := in.Engines.Extensions
	cases.SpaceDeletions = repos.OperationReader
	cases.SpaceReader, cases.SpaceCreator, cases.SpaceEditor, cases.SpaceIcons, cases.SpaceRemover = spaceusecase.New(
		repos.SpaceReader, repos.SpaceCreator, repos.SpaceEditor, repos.SpaceIcons, flows.Structure.space, repos.OperationReader, in.Files)
	cases.Folders = folderusecase.New(flows.Structure.read, flows.Structure.creator, flows.Structure.renamer, flows.Structure.mover,
		flows.Structure.deleter, repos.Folder, host)
	cases.Threads = threadusecase.New(threadPorts(in, flows))
	cases.Providers = providerusecase.New(in.Engines.Agents.Providers(), in.Engines.Agents.Providers(), in.Engines.Agents.Providers(),
		in.Engines.Agents.Providers(), in.Engines.Agents.Providers(), in.Engines.Agents.Providers())
	cases.PairCodes, cases.Clients = pairingusecase.New(repos.ClientReader, repos.ClientWriter)
	cases.Permissions = permissionusecase.New(host, in.Registry, in.Clock)
	cases.ExtensionInstalls, cases.ExtensionPower, cases.ExtensionReader = extensionusecase.New(flows.Extension.life, flows.Extension.life, in.Registry, host)
	cases.Slots = slot.New(flows.Extension.slot)
	if cases.SettingReader, cases.SettingWriter, err = settingusecase.New(repos.SettingValues, host, nil); err != nil {
		return cases, fmt.Errorf("app: setting usecase: %w", err)
	}
	cases.OperationReader, cases.OperationController, cases.OperationDismisser = operationusecase.New(
		repos.OperationReader, repos.OperationSettle, repos.OperationHide, flows.Reconcile.retry)
	return cases, nil
}

func threadPorts(
	in Inputs,
	flows *Flows,
) threadusecase.Ports {
	agents := in.Engines.Agents
	threads, runs, files, feed := agents.Threads(), agents.Runs(), agents.Attachments(), agents.Feed()
	return threadusecase.Ports{
		Creator: flows.Newthread.create, Submitter: flows.Newthread.provision, Retrier: flows.Newthread.reprovision, Mover: flows.Structure.mover, Deleter: flows.Structure.deleter,
		Registry: threads, Settings: threads, SurfaceSetter: threads, MoveCanceller: threads,
		Prompter: runs, Answerer: runs, Stopper: runs, Resumer: runs,
		Storage: files, Chunker: files,
		Snapshots: feed, Pages: feed, Evidence: feed, Surface: feed,
	}
}
