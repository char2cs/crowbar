package space

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type spaceStep struct {
	source      snapshot.Source
	destination Destination
}

func Impl(
	source snapshot.Source,
	destination Destination,
) (
	impl migrateapply.Routine,
) {
	return migrateapply.Routine{Apply: spaceStep{source: source, destination: destination}.apply}
}

func (s spaceStep) apply(
	ctx context.Context,
	env step.Env,
	cp *savepoint.Checkpoints,
) (
	total tally.Counts,
	err error,
) {
	present, err := location.Present(env.Home)
	if err != nil || !present {
		return nil, err
	}
	snapshot, err := s.source.Snapshot(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: spaces: read legacy store: %w", err)
	}
	items, err := planSpaces(snapshot)
	if err != nil {
		return nil, err
	}
	session, err := s.destination.Open(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: spaces: open destination: %w", err)
	}
	defer closeSpaceSession(session, &err)
	return nil, writeSpaceItems(ctx, session, cp, items)
}

func writeSpaceItems(
	ctx context.Context,
	session placement.Session,
	cp *savepoint.Checkpoints,
	items []placement.Item,
) error {
	for _, item := range items {
		if err := writeSpaceItem(ctx, session, cp, item); err != nil {
			return err
		}
	}
	return nil
}

func writeSpaceItem(
	ctx context.Context,
	session placement.Session,
	cp *savepoint.Checkpoints,
	item placement.Item,
) error {
	if cp.Done(item.Key) {
		return nil
	}
	if err := putSpaceItem(ctx, session, item); err != nil {
		return fmt.Errorf("migration: spaces: write %s: %w", item.Key, err)
	}
	if err := cp.Mark(item.Key, item.Counts); err != nil {
		return fmt.Errorf("migration: spaces: checkpoint %s: %w", item.Key, err)
	}
	return nil
}

func putSpaceItem(
	ctx context.Context,
	session placement.Session,
	item placement.Item,
) error {
	if item.Put == nil {
		return nil
	}
	return item.Put(ctx, session)
}

func planSpaces(
	snapshot snapshot.Snapshot,
) (
	items []placement.Item,
	err error,
) {
	repos := placement.OutsideRepos(snapshot)
	outside := map[string]legacy.Repository{}
	spaces := []string{}
	for _, p := range snapshot.Home.Projects {
		spaces = append(spaces, p.ID)
	}
	for _, r := range repos {
		outside[r.ID] = r
		spaces = append(spaces, r.ID)
	}
	folders, err := placement.FolderItems(snapshot, outside, spaces)
	if err != nil {
		return nil, err
	}
	return append(placement.Items(snapshot, repos), folders...), nil
}

func closeSpaceSession(
	session placement.Session,
	err *error,
) {
	*err = errors.Join(*err, session.Close())
}
