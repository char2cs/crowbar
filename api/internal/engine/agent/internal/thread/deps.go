package thread

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/recoverer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/remover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/renamer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type Deps struct {
	Records   *store.Store
	Running   remover.Running
	Placement placement.Placer
	Owners    placement.Owner
	Ledger    ledger.Ledger
	Footers   interface {
		DeclaresFooter(ctx context.Context, owner extension.ID) (bool, error)
	}
	Roots interface {
		Root(ctx context.Context, spaceID string) (string, error)
	}
	Permissions interface {
		Default(ctx context.Context) (string, error)
		Levels(ctx context.Context, providerID string) ([]string, error)
	}
	Providers interface {
		RequireEnabled(ctx context.Context, providerID string) error
	}
	Prompts    starter.Prompts
	Subtree    remover.Subtree
	Stopper    remover.Stopper
	Operations recoverer.Operations
	Runners    renamer.Runners
	Parks      interface {
		Preempt(
			threadID string,
		) (
			release func(),
		)
	}
	Dormancy interface {
		AwaitDormant(
			ctx context.Context,
			threadID string,
		) (
			runner model.Runner,
			live bool,
			err error,
		)
	}
	InChat func(ctx context.Context, threadID string)
	Now    func() time.Time
}

func (d Deps) declaresFooter(
	ctx context.Context,
	owner extension.ID,
) (
	bool,
	error,
) {
	return d.Footers.DeclaresFooter(ctx, owner)
}

func (d Deps) requireProvider(
	ctx context.Context,
	providerID string,
) error {
	return d.Providers.RequireEnabled(ctx, providerID)
}

func (d Deps) spaceRoot(
	ctx context.Context,
	spaceID string,
) (
	string,
	error,
) {
	return d.Roots.Root(ctx, spaceID)
}

func (d Deps) levels(
	ctx context.Context,
	providerID string,
) (
	[]string,
	error,
) {
	return d.Permissions.Levels(ctx, providerID)
}

func (d Deps) defaultLevel(
	ctx context.Context,
) (
	string,
	error,
) {
	return d.Permissions.Default(ctx)
}
