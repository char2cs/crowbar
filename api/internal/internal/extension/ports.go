package extension

import (
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	engineextension "github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func extensionPorts(
	e stack.Env,
	in stack.Layers,
) (
	ports engineextension.Ports,
	storage *adapterextension.Storage,
	err error,
) {
	ports = engineextension.Ports{
		State:      in.State,
		Broker:     in.Broker,
		Wasm:       in.Wasm,
		Registry:   in.Registry,
		Logger:     e.Logger,
		Home:       e.Home.Root(),
		Bundled:    engineextension.BundledGit(),
		Spaces:     in.Repos.SpaceReader,
		Settings:   in.Repos.SettingExt,
		Emitter:    in.Bus,
		Signals:    in.Bus,
		Folders:    extensionFolders(in),
		Threads:    extensionThreads(in),
		Operations: extensionOperations(in),
	}
	if ports.Storage, storage, err = extensionStorage(in); err != nil {
		return ports, nil, err
	}
	if ports.Stores, err = extensionStores(in); err != nil {
		return ports, nil, err
	}
	return ports, storage, nil
}

func extensionThreads(
	in stack.Layers,
) engineextension.ThreadPorts {
	threads := in.Agent.ExtensionThreads()
	return engineextension.ThreadPorts{Reader: threads, Creator: threads, Poster: threads, Mover: threads, Deleter: threads}
}

func extensionOperations(
	in stack.Layers,
) engineextension.OperationPorts {
	ops := in.Repos.ExtensionOps
	return engineextension.OperationPorts{Starter: ops, Lease: ops, Cancel: ops, Finisher: ops}
}
