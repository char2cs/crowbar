package threaddata

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func Impl(
	flush func(root string) error,
) (
	impl apply.Routine,
) {
	return apply.Routine{Apply: func(
		ctx context.Context,
		env migratestep.Env,
		cp *savepoint.Checkpoints,
	) (
		migratetally.Counts,
		error,
	) {
		return nil, applyThreadData(ctx, env, cp, flush)
	}}
}

func applyThreadData(
	ctx context.Context,
	env migratestep.Env,
	cp *savepoint.Checkpoints,
	flush func(root string) error,
) (
	err error,
) {
	items, err := dataItems(env.Home)
	if err != nil || len(items) == 0 {
		return err
	}
	copied, err := copyPending(ctx, env.Home, cp, items)
	if err != nil {
		return err
	}
	if err := flush(env.Home.Root()); err != nil {
		return fmt.Errorf("%s: flush the copies: %w", dataScope, err)
	}
	return settle(cp, items, copied)
}

func copyPending(
	ctx context.Context,
	held home.Home,
	cp *savepoint.Checkpoints,
	items []item,
) (
	copied map[string]migratetally.Counts,
	err error,
) {
	transcripts, err := openTranscripts(held)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, transcripts.close()) }()
	copied = map[string]migratetally.Counts{}
	for _, item := range items {
		if cp.Done(item.key()) {
			continue
		}
		if copied[item.key()], err = item.copyAcross(ctx, transcripts); err != nil {
			return nil, err
		}
	}
	return copied, nil
}

func markCopied(
	cp *savepoint.Checkpoints,
	key string,
	copied map[string]migratetally.Counts,
) error {
	counts, pending := copied[key]
	if !pending {
		return nil
	}
	if err := cp.Mark(key, counts); err != nil {
		return fmt.Errorf("%s: checkpoint %s: %w", dataScope, key, err)
	}
	return nil
}

func settle(
	cp *savepoint.Checkpoints,
	items []item,
	copied map[string]migratetally.Counts,
) error {
	for _, item := range items {
		if err := markCopied(cp, item.key(), copied); err != nil {
			return err
		}
		if err := item.removeOriginals(); err != nil {
			return err
		}
	}
	return nil
}
