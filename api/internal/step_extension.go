package internal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	folderextension "github.com/char2cs/crowbar/api/internal/app/repository/folder/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func openExtension(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	ports, storage, err := extensionPorts(e, in)
	if err != nil {
		return stack.Layers{}, nil, err
	}
	in.Storage = storage
	in.Stores = ports.Stores
	in.Extension = extension.New(ctx, ports)
	running := in.Extension
	bindExtensionCrash(e.Config.CrashBind, running)
	return in, running.Shutdown, nil
}

func bindExtensionCrash(
	bind func(run func(ctx context.Context, id string) error),
	running *extension.Extension,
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
	e stack.Env,
	in stack.Layers,
) (
	ports extension.Ports,
	storage *adapterextension.Storage,
	err error,
) {
	ports = extension.Ports{
		State:      in.State,
		Broker:     in.Broker,
		Wasm:       in.Wasm,
		Registry:   in.Registry,
		Logger:     e.Logger,
		Home:       e.Home.Root(),
		Bundled:    extension.BundledGit(),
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

func extensionFolders(
	in stack.Layers,
) extension.FolderPorts {
	repo := in.Repos.Folder
	folders := folderextension.NewFolders(repo)
	paths := folderextension.NewPaths(repo)
	return extension.FolderPorts{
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
	in stack.Layers,
) extension.ThreadPorts {
	threads := in.Agent.ExtensionThreads()
	return extension.ThreadPorts{Reader: threads, Creator: threads, Poster: threads, Mover: threads, Deleter: threads}
}

func extensionOperations(
	in stack.Layers,
) extension.OperationPorts {
	ops := in.Repos.ExtensionOps
	return extension.OperationPorts{Starter: ops, Lease: ops, Cancel: ops, Finisher: ops}
}

func extensionStorage(
	in stack.Layers,
) (
	ports extension.StoragePorts,
	storage *adapterextension.Storage,
	err error,
) {
	db := in.Adapters.Store(adapter.Extension)
	entries, err := adapterextension.NewEntries(db)
	if err != nil {
		return ports, nil, fmt.Errorf("storage entries: %w", err)
	}
	blobs, err := adapterextension.NewBlobs(db, in.Adapters.Blobs(), in.Adapters.Blobs())
	if err != nil {
		return ports, nil, fmt.Errorf("storage blobs: %w", err)
	}
	return extension.StoragePorts{
		Entries: entries, Writes: entries, Batches: entries,
		Blobs: blobs, Puts: blobs, Usage: adapterextension.NewUsage(db),
	}, adapterextension.NewStorage(entries, blobs), nil
}

func extensionStores(
	in stack.Layers,
) (
	stores extension.Stores,
	err error,
) {
	db := in.Adapters.Store(adapter.Extension)
	if stores.Idempotency, err = openRows[extension.IdempotencyRecord](db); err != nil {
		return stores, err
	}
	if stores.Migration, err = openRows[extension.MigrationRecord](db); err != nil {
		return stores, err
	}
	if stores.Constraints, err = openRows[extension.ConstraintRecord](db); err != nil {
		return stores, err
	}
	if stores.Revisions, err = openRows[extension.RevisionRecord](db); err != nil {
		return stores, err
	}
	return stores, extension.MigrateDecorations(db)
}
