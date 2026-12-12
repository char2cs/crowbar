package internal

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/core/metadata"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	brokerRunDir     = "run/broker"
	wasmCacheDir     = "cache/wasm"
	runDirMode       = 0o700
	exportCPUBudget  = 2 * time.Second
	exportWallBudget = 35 * time.Minute
)

func (b *builder) openExtension(
	ctx context.Context,
) (
	err error,
) {
	ports, err := b.extensionPorts(ctx)
	if err != nil {
		return err
	}
	b.extension = extension.New(ctx, ports)
	return nil
}

func (b *builder) extensionPorts(
	ctx context.Context,
) (
	ports extension.Ports,
	err error,
) {
	runDir := filepath.Join(b.home.Root(), brokerRunDir)
	if err = os.MkdirAll(runDir, runDirMode); err != nil {
		return ports, fmt.Errorf("run directory: %w", err)
	}
	if ports.State, err = os.OpenRoot(runDir); err != nil {
		return ports, fmt.Errorf("run directory: %w", err)
	}
	if b.broker, err = b.openBroker(runDir); err != nil {
		return ports, err
	}
	ports.Broker = b.broker
	if b.wasm, err = b.openWasm(ctx); err != nil {
		return ports, err
	}
	ports.Wasm = b.wasm
	ports.Registry = b.registry
	ports.Logger = b.logger
	ports.Home = b.home.Root()
	ports.Spaces = b.repos.SpaceReader
	ports.Settings = b.repos.SettingExt
	ports.Emitter = b.bus
	ports.Folders = b.extensionFolders()
	ports.Threads = b.extensionThreads()
	ports.Operations = b.extensionOperations()
	if ports.Storage, err = b.extensionStorage(); err != nil {
		return ports, err
	}
	ports.Stores, err = b.extensionStores()
	return ports, err
}

func (b *builder) openBroker(
	runDir string,
) (
	*broker.Broker,
	error,
) {
	opened, err := broker.New(os.Environ(), broker.DefaultLimits(), broker.SystemClock(), runDir, b.home.Root(),
		&http.Client{}, broker.SystemBackend(), b.logger)
	if err != nil {
		return nil, fmt.Errorf("broker: %w", err)
	}
	return opened, nil
}

func (b *builder) openWasm(
	ctx context.Context,
) (
	*runtime.Wacogo,
	error,
) {
	opened, err := runtime.New(ctx, runtime.Config{
		CacheDir:       filepath.Join(b.home.Root(), wasmCacheDir),
		Version:        metadata.GetVersion(),
		MemoryBudget:   runtime.GlobalMemoryBudget,
		InstanceMemory: runtime.DefaultInstanceMemory,
		Limits:         runtime.Limits{CPU: exportCPUBudget, Wall: exportWallBudget},
		Clock:          b.clock,
		Log:            io.Discard,
	})
	if err != nil {
		return nil, fmt.Errorf("runtime: %w", err)
	}
	return opened, nil
}

func (b *builder) extensionFolders() extension.FolderPorts {
	repo := b.repos.Folder
	folders := folder.NewExtensionFolders(repo)
	paths := folder.NewExtensionPaths(repo)
	return extension.FolderPorts{
		Lister:      folders,
		Writer:      folders,
		Ignore:      folder.NewExtensionIgnore(repo),
		Icons:       folder.NewExtensionIcons(repo),
		Allocator:   paths,
		Allocations: paths,
		Allocated:   repo.Allocations(),
	}
}

func (b *builder) extensionThreads() extension.ThreadPorts {
	threads := b.agent.ExtensionThreads()
	return extension.ThreadPorts{Reader: threads, Creator: threads, Poster: threads, Mover: threads, Deleter: threads}
}

func (b *builder) extensionOperations() extension.OperationPorts {
	ops := b.repos.ExtensionOps
	return extension.OperationPorts{Starter: ops, Lease: ops, Cancel: ops, Finisher: ops}
}

func (b *builder) extensionStorage() (
	storage extension.StoragePorts,
	err error,
) {
	db := b.adapters.Store(adapter.Extension)
	entries, err := adapterextension.NewEntries(db)
	if err != nil {
		return storage, fmt.Errorf("storage entries: %w", err)
	}
	blobs, err := adapterextension.NewBlobs(db, b.adapters.Blobs(), b.adapters.Blobs())
	if err != nil {
		return storage, fmt.Errorf("storage blobs: %w", err)
	}
	b.storage = adapterextension.NewStorage(entries, blobs)
	return extension.StoragePorts{
		Entries: entries, Writes: entries, Batches: entries,
		Blobs: blobs, Puts: blobs, Usage: adapterextension.NewUsage(db),
	}, nil
}

func (b *builder) extensionStores() (
	stores extension.Stores,
	err error,
) {
	db := b.adapters.Store(adapter.Extension)
	if stores.Idempotency, err = openRows[extension.IdempotencyRecord](db); err != nil {
		return stores, err
	}
	if stores.Migration, err = openRows[extension.MigrationRecord](db); err != nil {
		return stores, err
	}
	if stores.Constraints, err = openRows[extension.ConstraintRecord](db); err != nil {
		return stores, err
	}
	stores.Revisions, err = openRows[extension.RevisionRecord](db)
	return stores, err
}
