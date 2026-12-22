package data

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func Impl() (
	impl apply.Routine,
) {
	return apply.Routine{Apply: applyThreadData}
}

func applyThreadData(
	ctx context.Context,
	env migratestep.Env,
	cp *savepoint.Checkpoints,
) (
	counts migratetally.Counts,
	err error,
) {
	items, err := dataItems(env.Home)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	transcripts, err := openDataTranscripts(env.Home)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, transcripts.close()) }()
	for _, item := range items {
		if err := moveItem(ctx, cp, transcripts, item); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

func moveItem(
	ctx context.Context,
	cp *savepoint.Checkpoints,
	transcripts dataTranscripts,
	item dataItem,
) (
	err error,
) {
	if err := copyPending(ctx, cp, transcripts, item); err != nil {
		return err
	}
	return item.removeOriginals()
}

func copyPending(
	ctx context.Context,
	cp *savepoint.Checkpoints,
	transcripts dataTranscripts,
	item dataItem,
) (
	err error,
) {
	if cp.Done(item.key()) {
		return nil
	}
	counts, err := item.copyAcross(ctx, transcripts)
	if err != nil {
		return err
	}
	if err := cp.Mark(item.key(), counts); err != nil {
		return fmt.Errorf("%s: checkpoint %s: %w", dataScope, item.key(), err)
	}
	return nil
}
