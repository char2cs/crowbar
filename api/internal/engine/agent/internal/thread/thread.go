package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/create"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fail"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/importer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/move"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/recovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/remove"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/rename"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/retry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/settings"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/start"
	threadstate "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

type Thread struct {
	*create.Creator
	*remove.Deleter
	*fail.Failer
	*importer.Importer
	*move.Mover
	*recovery.Recoverer
	*rename.Renamer
	*retry.Retrier
	*settings.Setter
	*start.Starter
	deps Deps
}

func New(
	deps Deps,
) *Thread {
	creator := create.New(create.Deps{
		Records:     deps.Records,
		Placement:   deps.Placement,
		Owners:      deps.Owners,
		Footers:     deps.Footers,
		Roots:       deps.Roots,
		Permissions: deps.Permissions,
		Providers:   deps.Providers,
		Now:         deps.Now,
	})
	failer := fail.New(fail.Deps{Records: deps.Records})
	return &Thread{
		Creator: creator,
		Deleter: remove.New(remove.Deps{
			Records: deps.Records,
			Running: deps.Running,
			Stopper: deps.Stopper,
			Subtree: deps.Subtree,
		}),
		Failer: failer,
		Importer: importer.New(importer.Deps{
			Records:   deps.Records,
			Placement: deps.Placement,
			Existing:  creator,
		}),
		Mover: move.New(move.Deps{
			Ledger:    deps.Ledger,
			Placement: deps.Placement,
			Records:   deps.Records,
			Roots:     deps.Roots,
		}),
		Recoverer: recovery.New(recovery.Deps{
			Operations: deps.Operations,
			Records:    deps.Records,
			Failer:     failer,
		}),
		Renamer: rename.New(rename.Deps{
			Records: deps.Records,
			Runners: deps.Runners,
		}),
		Retrier: retry.New(retry.Deps{Records: deps.Records}),
		Setter: settings.New(settings.Deps{
			Permissions: deps.Permissions,
			Records:     deps.Records,
		}),
		Starter: start.New(start.Deps{
			Prompts: deps.Prompts,
			Records: deps.Records,
			Failer:  failer,
		}),
		deps: deps,
	}
}

func (t *Thread) Get(
	ctx context.Context,
	id string,
) (
	threadrecord.Record,
	error,
) {
	return t.deps.Records.Get(ctx, id)
}

func (t *Thread) State(
	ctx context.Context,
	id string,
) (
	string,
	error,
) {
	record, err := t.deps.Records.Get(ctx, id)
	if err != nil {
		return "", err
	}
	state := threadstate.Of(record)
	if state == threadstate.Ready && t.deps.Running.Is(id) {
		return threadstate.Running, nil
	}
	return state, nil
}
