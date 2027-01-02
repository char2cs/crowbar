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
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
)

type Thread struct {
	creating   creator.Creator
	removing   remover.Remover
	failing    failer.Failer
	importing  importer.Importer
	moving     mover.Mover
	recovering recoverer.Recoverer
	renaming   renamer.Renamer
	retrying   retrier.Retrier
	setting    setter.Setter
	starting   starter.Starter
	running    Running
	records    *store.Store
}

func New(
	deps Deps,
) *Thread {
	creating := creator.New(creator.Deps{
		Records:         deps.Records,
		Ledger:          deps.Ledger,
		Placement:       deps.Placement,
		Owners:          deps.Owners,
		DeclaresFooter:  deps.declaresFooter,
		RequireProvider: deps.requireProvider,
		SpaceRoot:       deps.spaceRoot,
		DefaultLevel:    deps.defaultLevel,
		Levels:          deps.levels,
		Now:             deps.Now,
	})
	failing := failer.New(failer.Deps{Records: deps.Records})
	return &Thread{
		creating: creating,
		removing: remover.New(
			deps.Records,
			deps.Running,
			deps.Stopper,
			deps.Subtree,
			deps.Parks,
			deps.Dormancy,
		),
		failing: failing,
		importing: importer.New(importer.Deps{
			Records:   deps.Records,
			Placement: deps.Placement,
			Existing:  creating,
		}),
		moving: mover.New(
			deps.Ledger,
			deps.Placement,
			deps.Records,
			deps.spaceRoot,
		),
		recovering: recoverer.New(recoverer.Deps{
			Operations: deps.Operations,
			Records:    deps.Records,
			Failer:     failing,
		}),
		renaming: renamer.New(renamer.Deps{
			Records: deps.Records,
			Runners: deps.Runners,
		}),
		retrying: retrier.New(retrier.Deps{Records: deps.Records}),
		setting: setter.New(setter.Deps{
			Permissions: deps.Permissions,
			Records:     deps.Records,
			InChat:      deps.InChat,
		}),
		starting: starter.New(
			deps.Prompts,
			deps.Records,
			failing,
			deps.InChat,
		),
		running: deps.Running,
		records: deps.Records,
	}
}

func (t *Thread) Get(
	ctx context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return t.records.Get(ctx, id)
}

func (t *Thread) State(
	ctx context.Context,
	id string,
) (
	string,
	error,
) {
	current, err := t.records.Get(ctx, id)
	if err != nil {
		return "", err
	}
	state := record.StateOf(current)
	if state == record.StateReady && t.running.Is(id) {
		return record.StateRunning, nil
	}
	return state, nil
}
