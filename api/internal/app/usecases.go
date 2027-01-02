package app

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flowset"
	"github.com/char2cs/crowbar/api/internal/core/computer"

	extensionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/slot"
	folderusecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	operationusecase "github.com/char2cs/crowbar/api/internal/app/usecase/operation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/controlling"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/dismissal"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/reading"
	pairingusecase "github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
	permissionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	providerusecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	settingusecase "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
	settingread "github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
	spaceusecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	spaceread "github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/removal"
	threadusecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type Usecases struct {
	SpaceReader         spaceread.Reader
	SpaceCreator        creation.Creator
	SpaceEditor         editing.Editor
	SpaceIcons          icon.Icon
	SpaceRemover        removal.Remover
	SpaceDeletions      spaceread.Deletions
	Folders             folderusecase.Usecase
	Threads             threadusecase.Usecase
	Providers           providerusecase.Usecase
	PairCodes           pairingusecase.Codes
	Clients             pairingusecase.Clients
	Permissions         permissionusecase.Approvals
	ExtensionInstalls   installation.Installs
	ExtensionPower      power.Power
	ExtensionReader     contribution.Reader
	SettingReader       settingread.Reader
	SettingWriter       writing.Writer
	OperationReader     reading.Reader
	OperationController controlling.Controller
	OperationDismisser  dismissal.Dismisser
	Slots               slot.Slot
}

func newUsecases(
	in Inputs,
	flows *flowset.Flows,
) (
	cases Usecases,
	err error,
) {
	repos := in.Repositories
	host := in.Engines.Extensions
	cases.SpaceDeletions = repos.Operation.Reader
	spaces := spaceusecase.New(
		repos.Space.Reader, repos.Space.Creator, repos.Space.Editor, repos.Space.Icons, flows.Structure.Space, repos.Operation.Reader, in.Files,
	)
	cases.SpaceReader, cases.SpaceCreator, cases.SpaceEditor, cases.SpaceIcons, cases.SpaceRemover = spaces.Reader, spaces.Creator, spaces.Editor, spaces.Icons, spaces.Remover
	cases.Folders = folderusecase.New(flows.Structure.Read, flows.Structure.Create, flows.Structure.Rename, flows.Structure.Move,
		flows.Structure.Delete, repos.Folder)
	cases.Threads = threadusecase.New(threadPorts(in, flows))
	cases.Providers = providerusecase.New(in.Engines.Agents.Providers, in.Engines.Agents.Providers, in.Engines.Agents.Providers,
		in.Engines.Agents.Providers, in.Engines.Agents.Descriptors, in.Engines.Agents.Providers, repos.Folder.Access.Folders)
	cases.PairCodes, cases.Clients = pairingusecase.New(repos.ClientReader, repos.ClientWriter, computer.System)
	cases.Permissions = permissionusecase.New(host.Grant, in.Registry.Records, in.Clock)
	extensionReads := struct {
		extension.Decision
		extension.Registry
		extension.Grant
	}{host.Decision, host.Registry, host.Grant}
	extensions := extensionusecase.New(flows.Extension.Life.Install, flows.Extension.Life.Switch, in.Registry.Records, host.Contribution, host.View, in.Clock, extensionReads)
	cases.ExtensionInstalls, cases.ExtensionPower, cases.ExtensionReader = extensions.Installs, extensions.Power, extensions.Reads
	cases.Slots = slot.New(flows.Extension.Slot)
	if cases.SettingReader, cases.SettingWriter, err = settingusecase.New(repos.SettingValues, host.Registry, host.Contribution, nil); err != nil {
		return cases, fmt.Errorf("app: setting usecase: %w", err)
	}
	operations := operationusecase.New(repos.Operation.Reader, repos.Operation.Settler, repos.Operation.Dismisser, flows.Reconcile.Resume)
	cases.OperationReader, cases.OperationController, cases.OperationDismisser = operations.Reader, operations.Controller, operations.Dismisser
	return cases, nil
}

func threadPorts(
	in Inputs,
	flows *flowset.Flows,
) threadusecase.Ports {
	agents := in.Engines.Agents
	reader, editor, runs, files, feed := agents.ThreadReader, agents.ThreadEditor, agents.Runs, agents.Attachments, agents.Feed
	return threadusecase.Ports{
		Creator: flows.Newthread.Flows.Create, Submitter: flows.Newthread.Provision, Retrier: flows.Newthread.Reprovision, Mover: flows.Structure.Move, Deleter: flows.Structure.Delete,
		Registry: reader, Settings: editor, SurfaceSetter: editor, MoveCanceller: flows.Structure.Move,
		Prompter: runs, Answerer: runs, Stopper: runs, Resumer: runs,
		Storage: files, Chunker: files,
		Snapshots: feed, Pages: feed, Evidence: feed, Surface: feed,
	}
}
