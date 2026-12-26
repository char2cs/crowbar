package dependency

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/adapter/store/idempotency"
	"github.com/char2cs/crowbar/api/internal/app/repository/client"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/repository/setting"
	"github.com/char2cs/crowbar/api/internal/app/repository/space"
)

type Repositories struct {
	Space         *space.Repository
	Folder        *folder.Repository
	ClientReader  client.Reader
	ClientWriter  client.Writer
	SettingValues *setting.Values
	SettingExt    *setting.ExtensionSettings
	Operation     *operation.Repository
	Answers       idempotency.Store
}

func NewRepositories(
	ctx context.Context,
	adapters adapter.Container,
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
	if r.Operation != nil {
		r.Operation.Close()
	}
}

func (r *Repositories) openSpaces(
	adapters adapter.Container,
) (
	err error,
) {
	r.Space, err = space.New(adapters.Store(adapter.Space))
	if err != nil {
		return fmt.Errorf("app: space repository: %w", err)
	}
	return nil
}

func (r *Repositories) openFolders(
	ctx context.Context,
	adapters adapter.Container,
) (
	err error,
) {
	events, _ := adapters.EventStore(adapter.Folder)
	snapshots, _ := adapters.SnapshotStore(adapter.Folder)
	r.Folder, err = folder.New(
		ctx, adapters.Store(adapter.Folder), events, snapshots, adapters.Blobs(), adapters.Home().Root(), r.Space.Reader,
	)
	if err != nil {
		return fmt.Errorf("app: folder repository: %w", err)
	}
	return nil
}

func (r *Repositories) openSmall(
	ctx context.Context,
	adapters adapter.Container,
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
	adapters adapter.Container,
	clock Clock,
) (
	err error,
) {
	r.Answers, err = idempotency.New(adapters.Store(adapter.Client), clock.Now)
	if err != nil {
		return fmt.Errorf("app: answer repository: %w", err)
	}
	r.Operation, err = operation.New(ctx, adapters.Store(adapter.Operation), clock, r.Answers, func(failure error) {
		slog.Warn("app: expiry", "err", failure)
	})
	if err != nil {
		return fmt.Errorf("app: operation repository: %w", err)
	}
	return nil
}
