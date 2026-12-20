package internal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	folderextension "github.com/char2cs/crowbar/api/internal/app/repository/folder/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

func openExtension(
	ctx context.Context,
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	ports, storage, err := extensionPorts(e, in)
	if err != nil {
		return layers{}, nil, err
	}
	in.storage = storage
	in.stores = ports.Stores
	in.extension = extension.New(ctx, ports)
	running := in.extension
	bindExtensionCrash(e.cfg.crashBind, running)
	return in, running.Shutdown, nil
}

func bindExtensionCrash(
	bind func(run func(ctx context.Context, id string) error),
	running extension.Extension,
) {
	if bind == nil {
		return
	}
	bind(func(
		ctx context.Context,
		id string,
	) error {
		parsed, err := domainextension.NewID(id)
		if err != nil {
			return fmt.Errorf("crash extension: %w", err)
		}
		return running.Crash(ctx, parsed)
	})
}

func extensionPorts(
	e env,
	in layers,
) (
	ports wire.Ports,
	storage *adapterextension.Storage,
	err error,
) {
	ports = wire.Ports{
		State:      in.state,
		Broker:     in.broker,
		Wasm:       in.wasm,
		Registry:   in.registry,
		Logger:     e.logger,
		Home:       e.home.Root(),
		Bundled:    extension.BundledGit(),
		Spaces:     in.repos.SpaceReader,
		Settings:   in.repos.SettingExt,
		Emitter:    in.bus,
		Signals:    in.bus,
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

func extensionFolders(
	in layers,
) wire.FolderPorts {
	repo := in.repos.Folder
	folders := folderextension.NewFolders(repo)
	paths := folderextension.NewPaths(repo)
	return wire.FolderPorts{
		Lister:      folders,
		Writer:      folders,
		Ignore:      folderextension.NewIgnore(repo),
		Icons:       folderextension.NewIcons(repo),
		Allocator:   paths,
		Allocations: paths,
		Allocated:   folderextension.NewAllocations(repo),
	}
}

func extensionThreads(
	in layers,
) wire.ThreadPorts {
	threads := in.agent.ExtensionThreads()
	return wire.ThreadPorts{Reader: threads, Creator: threads, Poster: threads, Mover: threads, Deleter: threads}
}

func extensionOperations(
	in layers,
) wire.OperationPorts {
	ops := in.repos.ExtensionOps
	return wire.OperationPorts{Starter: ops, Lease: ops, Cancel: ops, Finisher: ops}
}

func extensionStorage(
	in layers,
) (
	ports wire.StoragePorts,
	storage *adapterextension.Storage,
	err error,
) {
	db := in.adapters.Store(adapter.Extension)
	entries, err := adapterextension.NewEntries(db)
	if err != nil {
		return ports, nil, fmt.Errorf("storage entries: %w", err)
	}
	blobs, err := adapterextension.NewBlobs(db, in.adapters.Blobs(), in.adapters.Blobs())
	if err != nil {
		return ports, nil, fmt.Errorf("storage blobs: %w", err)
	}
	return wire.StoragePorts{
		Entries: entries, Writes: entries, Batches: entries,
		Blobs: blobs, Puts: blobs, Usage: adapterextension.NewUsage(db),
	}, adapterextension.NewStorage(entries, blobs), nil
}

func extensionStores(
	in layers,
) (
	stores wire.Stores,
	err error,
) {
	db := in.adapters.Store(adapter.Extension)
	if stores.Idempotency, err = openRows[record.Idempotency](db); err != nil {
		return stores, err
	}
	if stores.Migration, err = openRows[record.Migration](db); err != nil {
		return stores, err
	}
	if stores.Constraints, err = openRows[record.Constraint](db); err != nil {
		return stores, err
	}
	if stores.Revisions, err = openRows[record.Revision](db); err != nil {
		return stores, err
	}
	return stores, wire.Migrate(db)
}
