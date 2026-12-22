package space

import (
	"context"
	"errors"
	"fmt"

	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/spaceplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type spaceStep struct {
	source      Source
	destination Destination
}

func Impl(
	source Source,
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
	present, err := viewdb.Present(env.Home)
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
	session spaceplan.Session,
	cp *savepoint.Checkpoints,
	items []spaceplan.Item,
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
	session spaceplan.Session,
	cp *savepoint.Checkpoints,
	item spaceplan.Item,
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
	session spaceplan.Session,
	item spaceplan.Item,
) error {
	if item.Put == nil {
		return nil
	}
	return item.Put(ctx, session)
}

func planSpaces(
	snapshot snapshotpkg.Snapshot,
) (
	items []spaceplan.Item,
	err error,
) {
	repos := spaceplan.OutsideRepos(snapshot)
	outside := map[string]workspace.Repository{}
	spaces := []string{}
	for _, p := range snapshot.Home.Projects {
		spaces = append(spaces, p.ID)
	}
	for _, r := range repos {
		outside[r.ID] = r
		spaces = append(spaces, r.ID)
	}
	folders, err := spaceplan.FolderItems(snapshot, outside, spaces)
	if err != nil {
		return nil, err
	}
	return append(spaceplan.Items(snapshot, repos), folders...), nil
}

func closeSpaceSession(
	session spaceplan.Session,
	err *error,
) {
	*err = errors.Join(*err, session.Close())
}
