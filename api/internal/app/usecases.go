package app

import (
	"fmt"

	extensionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	folderusecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	operationusecase "github.com/char2cs/crowbar/api/internal/app/usecase/operation"
	pairingusecase "github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
	permissionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	providerusecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	settingusecase "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
	spaceusecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
	threadusecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type Usecases struct {
	SpaceReader         spaceusecase.Reader
	SpaceCreator        spaceusecase.Creator
	SpaceEditor         spaceusecase.Editor
	SpaceIcons          spaceusecase.Icons
	SpaceRemover        spaceusecase.Remover
	SpaceDeletions      spaceusecase.Deletions
	Folders             folderusecase.Usecase
	Threads             threadusecase.Usecase
	Providers           providerusecase.Usecase
	PairCodes           pairingusecase.Codes
	Clients             pairingusecase.Clients
	Permissions         permissionusecase.Approvals
	ExtensionInstalls   extensionusecase.Installs
	ExtensionPower      extensionusecase.Power
	ExtensionReader     extensionusecase.Reader
	SettingReader       settingusecase.Reader
	SettingWriter       settingusecase.Writer
	OperationReader     operationusecase.Reader
	OperationController operationusecase.Controller
	OperationDismisser  operationusecase.Dismisser
	Slots               extensionusecase.Slots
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
	cases.Slots = extensionusecase.NewSlots(flows.Extension.slot)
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
