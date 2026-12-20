package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/importer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/failer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/mover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/recoverer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/remover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/renamer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/retrier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/setter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"
)

type Thread struct {
	*creator.Creator
	*remover.Remover
	*failer.Failer
	*importer.Importer
	*mover.Mover
	*recoverer.Recoverer
	*renamer.Renamer
	*retrier.Retrier
	*setter.Setter
	*starter.Starter
	deps Deps
}

func New(
	deps Deps,
) *Thread {
	creating := creator.New(creator.Deps{
		Records:         deps.Records,
		Placement:       deps.Placement,
		Owners:          deps.Owners,
		DeclaresFooter:  deps.declaresFooter,
		RequireProvider: deps.requireProvider,
		SpaceRoot:       deps.spaceRoot,
		DefaultLevel:    deps.defaultLevel,
		Now:             deps.Now,
	})
	failing := failer.New(failer.Deps{Records: deps.Records})
	return &Thread{
		Creator: creating,
		Remover: remover.New(remover.Deps{
			Records: deps.Records,
			Running: deps.Running,
			Stopper: deps.Stopper,
			Subtree: deps.Subtree,
		}),
		Failer: failing,
		Importer: importer.New(importer.Deps{
			Records:   deps.Records,
			Placement: deps.Placement,
			Existing:  creating,
		}),
		Mover: mover.New(mover.Deps{
			Ledger:    deps.Ledger,
			Placement: deps.Placement,
			Records:   deps.Records,
			SpaceRoot: deps.spaceRoot,
		}),
		Recoverer: recoverer.New(recoverer.Deps{
			Operations: deps.Operations,
			Records:    deps.Records,
			Failer:     failing,
		}),
		Renamer: renamer.New(renamer.Deps{
			Records: deps.Records,
			Runners: deps.Runners,
		}),
		Retrier: retrier.New(retrier.Deps{Records: deps.Records}),
		Setter: setter.New(setter.Deps{
			Permissions: deps.Permissions,
			Records:     deps.Records,
		}),
		Starter: starter.New(starter.Deps{
			Prompts: deps.Prompts,
			Records: deps.Records,
			Failer:  failing,
		}),
		deps: deps,
	}
}

func (t *Thread) Get(
	ctx context.Context,
	id string,
) (
	record.Record,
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
	current, err := t.deps.Records.Get(ctx, id)
	if err != nil {
		return "", err
	}
	state := record.StateOf(current)
	if state == record.StateReady && t.deps.Running.Is(id) {
		return record.StateRunning, nil
	}
	return state, nil
}
