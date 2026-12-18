package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/intent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/lease"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/agent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/extension"
	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/app/repository/client"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/repository/setting"
	"github.com/char2cs/crowbar/api/internal/app/repository/space"
)

type Repositories struct {
	SpaceReader     space.Reader
	SpaceCreator    space.Creator
	SpaceEditor     space.Editor
	SpaceIcons      space.Icons
	SpaceRemover    space.Remover
	Folder          *folder.Repository
	ClientReader    client.Reader
	ClientWriter    client.Writer
	SettingValues   *setting.Values
	SettingExt      *setting.ExtensionSettings
	OperationReader operation.Reader
	OperationStart  operation.Starter
	OperationStep   operation.Progressor
	OperationSettle operation.Settler
	OperationHide   operation.Dismisser
	Intents         *intent.Keeper
	Lease           lease.Lease
	AgentOps        *agent.Operations
	ExtensionOps    *extension.Operations
	stopExpiry      func()
}

func NewRepositories(
	ctx context.Context,
	adapters *adapter.Container,
	clock Clock,
) (
	repos *Repositories,
	err error,
) {
	repos = &Repositories{}
	if err = repos.openSpaces(adapters); err != nil {
		return nil, err
	}
	if err = repos.openFolders(ctx, adapters); err != nil {
		return nil, err
	}
	if err = repos.openSmall(ctx, adapters); err != nil {
		return nil, err
	}
	if err = repos.openOperations(ctx, adapters, clock); err != nil {
		return nil, err
	}
	return repos, nil
}

func (r *Repositories) Close() {
	if r.stopExpiry != nil {
		r.stopExpiry()
	}
}

func (r *Repositories) openSpaces(
	adapters *adapter.Container,
) (
	err error,
) {
	r.SpaceReader, r.SpaceCreator, r.SpaceEditor, r.SpaceIcons, r.SpaceRemover, err = space.New(
		adapters.Store(adapter.Space))
	if err != nil {
		return fmt.Errorf("app: space repository: %w", err)
	}
	return nil
}

func (r *Repositories) openFolders(
	ctx context.Context,
	adapters *adapter.Container,
) (
	err error,
) {
	events, _ := adapters.EventStore(adapter.Folder)
	snapshots, _ := adapters.SnapshotStore(adapter.Folder)
	r.Folder, err = folder.New(
		ctx, adapters.Store(adapter.Folder), events, snapshots, adapters.Blobs(), adapters.Home().Root())
	if err != nil {
		return fmt.Errorf("app: folder repository: %w", err)
	}
	return nil
}

func (r *Repositories) openSmall(
	ctx context.Context,
	adapters *adapter.Container,
) (
	err error,
) {
	if r.ClientReader, r.ClientWriter, err = client.New(adapters.Store(adapter.Client)); err != nil {
		return fmt.Errorf("app: client repository: %w", err)
	}
	if r.SettingValues, r.SettingExt, err = setting.New(ctx, adapters.Store(adapter.Setting)); err != nil {
		return fmt.Errorf("app: setting repository: %w", err)
	}
	return nil
}

func (r *Repositories) openOperations(
	ctx context.Context,
	adapters *adapter.Container,
	clock Clock,
) (
	err error,
) {
	db := adapters.Store(adapter.Operation)
	r.OperationReader, r.OperationStart, r.OperationStep, r.OperationSettle, r.OperationHide, err = operation.New(
		ctx, db, clock)
	if err != nil {
		return fmt.Errorf("app: operation repository: %w", err)
	}
	if r.Intents, err = intent.New(ctx, db, clock); err != nil {
		return fmt.Errorf("app: operation intents: %w", err)
	}
	if r.Lease, err = lease.New(ctx, db, clock); err != nil {
		return fmt.Errorf("app: operation lease: %w", err)
	}
	if r.AgentOps, err = agent.New(ctx, db, clock); err != nil {
		return fmt.Errorf("app: agent operations: %w", err)
	}
	if r.ExtensionOps, err = extension.New(ctx, db, clock); err != nil {
		return fmt.Errorf("app: extension operations: %w", err)
	}
	r.stopExpiry, err = lease.StartExpiry(ctx, db, clock, func(failure error) {
		slog.Warn("app: operation lease expiry", "err", failure)
	})
	if err != nil {
		return fmt.Errorf("app: operation expiry: %w", err)
	}
	return nil
}
