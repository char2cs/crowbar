package extension

import (
	"fmt"
	"os"

	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

func extensionPorts(
	e stack.Env,
	in stack.Layers,
) (
	ports wire.Ports,
	storage adapterextension.Storage,
	err error,
) {
	userHome, err := os.UserHomeDir()
	if err != nil {
		return ports, nil, fmt.Errorf("extension: user home: %w", err)
	}
	carried, err := extension.Bundled()
	if err != nil {
		return ports, nil, fmt.Errorf("extension: what comes with Crowbar: %w", err)
	}
	ports = wire.Ports{
		State:       in.State,
		Clock:       e.Clock,
		Broker:      in.Broker,
		Wasm:        in.Wasm,
		Identifiers: system.NewIdentifiers(),
		Registry:    in.Registry,
		Logger:      e.Logger,
		Home:        e.Home.Extensions(),
		UserHome:    userHome,
		CrowbarHome: e.Home.Root(),
		Bundled:     carried,
		Spaces:      in.Repos.Space.Reader,
		Settings:    in.Repos.SettingExt,
		Retirer:     writing.NewRetirer(in.Repos.SettingValues),
		Emitter:     in.Bus,
		Signals:     in.Bus,
		Folders:     extensionFolders(in),
		Threads:     extensionThreads(in),
		Operations:  extensionOperations(in),
		ToolLimits:  in.Agent.ToolLimits,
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
) port.ThreadPorts {
	threads := in.Agent.ExtensionThreads
	return port.ThreadPorts{Reader: threads, Creator: threads, Poster: threads, Mover: threads, Deleter: structure.NewThreadDeleter(threads, in.Repos.Folder, in.Agent.ThreadReader)}
}

func extensionOperations(
	in stack.Layers,
) port.OperationPorts {
	ops := in.Repos.Operation.Extension
	return port.OperationPorts{Starter: ops, Lease: ops, Cancel: ops, Finisher: ops}
}
