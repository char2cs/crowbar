package record

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/recoverer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/remover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/renamer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

func NewThreadStage(
	records *store.Store,
	running remover.Running,
	placer placement.Placer,
	owners placement.Owner,
	history ledger.Ledger,
	footers env.Footer,
	roots placement.Folders,
	defaults interface {
		Get(ctx context.Context) (string, error)
	},
	descriptors descriptor.Registry,
	levels permission.Levels,
	providers interface {
		RequireEnabled(ctx context.Context, providerID string) error
	},
	prompts starter.Prompts,
	subtree remover.Subtree,
	stopper remover.Stopper,
	operations recoverer.Operations,
	runners interface {
		renamer.Runners
		AwaitDormant(
			ctx context.Context,
			threadID string,
		) (
			runner model.Runner,
			live bool,
			err error,
		)
	},
	parks interface {
		Preempt(
			threadID string,
		) (
			release func(),
		)
	},
	inChat func(ctx context.Context, threadID string),
	now func() time.Time,
) *thread.Thread {
	return thread.New(thread.Deps{
		Records:   records,
		Running:   running,
		Placement: placer,
		Owners:    owners,
		Ledger:    history,
		Footers:   footers,
		Roots:     roots,
		Permissions: permissionSettings{
			defaults:    defaults,
			descriptors: descriptors,
			levels:      levels,
		},
		Providers:  providers,
		Prompts:    prompts,
		Subtree:    subtree,
		Stopper:    stopper,
		Operations: operations,
		Runners:    runners,
		Parks:      parks,
		Dormancy:   runners,
		InChat:     inChat,
		Now:        now,
	})
}
